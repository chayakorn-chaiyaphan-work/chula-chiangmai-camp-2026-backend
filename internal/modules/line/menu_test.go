package line

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

const testSubject = "U1234567890abcdef1234567890abcdef"

func testMenus() Menus {
	id := func(letter string) string { return "richmenu-" + strings.Repeat(letter, 32) }
	return Menus{Guest: id("a"), Participant: id("b"), Staff: id("c"), Mentor: id("d"), Activity: id("e"), Admin: id("f")}
}

func TestMenuTargets(t *testing.T) {
	m := testMenus()
	if m.Validate() != nil {
		t.Fatal("valid menu IDs rejected")
	}
	for _, tc := range []struct {
		role, kind, dept string
		enabled, closed  bool
		want             string
	}{
		{"participant", "", "", true, false, ""},
		{"participant", "participant", "", true, false, m.Participant},
		{"staff", "staff", "NURSE", true, false, m.Staff},
		{"staff", "staff", "GROUP", true, false, m.Mentor},
		{"staff", "staff", "ACTIVITY", true, false, m.Activity},
		{"staff", "", "", true, false, ""},
		{"admin", "", "", true, true, m.Admin},
		{"admin", "staff", "GROUP", false, false, ""},
		{"participant", "participant", "", true, true, ""},
	} {
		if got := m.target(account{role: tc.role, kind: tc.kind, departments: []string{tc.dept}, enabled: tc.enabled, closed: tc.closed}); got != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
	}
	m.Admin = m.Staff
	if m.Validate() == nil {
		t.Fatal("duplicate menu accepted")
	}
	m.Admin = ""
	if m.Validate() == nil {
		t.Fatal("missing menu accepted")
	}
}

func TestMenuFollow(t *testing.T) {
	h := NewWebhookHandler("secret", zerolog.Nop())
	calls := 0
	h.RefreshMenus = func(_ context.Context, ids []string) error {
		calls++
		if len(ids) != 1 || ids[0] != testSubject {
			t.Error("unexpected subjects")
		}
		return nil
	}
	app := fiber.New()
	app.Post("/", h.Handle)
	body := []byte(`{"events":[{"type":"follow","source":{"userId":"` + testSubject + `"}},{"type":"message","source":{"userId":"` + testSubject + `"}}]}`)
	for _, key := range []string{"wrong", "secret"} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(string(body)))
		req.Header.Set("X-Line-Signature", testSignature(key, body))
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if key == "wrong" && calls != 0 {
			t.Fatal("unsigned refresh")
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}

// Uses temporary tables on one connection, never the production account tables.
func TestMenuSyncPostgres(t *testing.T) {
	url := os.Getenv("MENU_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set MENU_TEST_DATABASE_URL to run PostgreSQL integration")
	}
	ctx := t.Context()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 1
	cfg.ConnConfig.RuntimeParams["search_path"] = "pg_temp"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	exec := func(q string) {
		t.Helper()
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	migration, err := os.ReadFile("../../../migrations/000019_line_rich_menus.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	exec(strings.Replace(string(migration), "CREATE TABLE", "CREATE TEMP TABLE", 1))
	exec(`CREATE TEMP TABLE users(id int,line_user_id text,role text,is_active boolean);
 CREATE TEMP TABLE camp_people(user_id int,kind text,departments text[],suspended boolean,purged_at timestamptz);
 CREATE TEMP TABLE camp_settings(closed_at timestamptz);
 INSERT INTO camp_settings VALUES(NULL);
 INSERT INTO users VALUES(1,'` + testSubject + `','participant',true),(2,'preview:x','admin',true)`)
	var calls []string
	status := 200
	client := NewClient("", "token")
	client.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "Bearer token" {
			t.Fatal("authorization missing")
		}
		calls = append(calls, r.Method+" "+r.URL.Path)
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})
	m := testMenus()
	s := MenuSync{pool, client, m}
	step := func(want string) {
		t.Helper()
		changes, err := s.changes(ctx)
		if err != nil {
			t.Fatal(err)
		}
		calls = nil
		for _, c := range changes {
			if err := s.apply(ctx, c); (err != nil) != (status != 200) {
				t.Fatalf("apply: %v", err)
			}
		}
		if strings.Join(calls, ",") != want {
			t.Fatalf("got %v want %q", calls, want)
		}
	}
	path := "/v2/bot/user/" + testSubject + "/richmenu"
	s.Menus = Menus{AdminOnly: true, Admin: m.Admin}
	step("")
	exec("UPDATE users SET role='admin' WHERE id=1")
	step("POST " + path + "/" + m.Admin)
	step("")
	exec("UPDATE users SET role='participant' WHERE id=1")
	step("DELETE " + path)
	s.Menus = m
	step("POST /v2/bot/user/all/richmenu/" + m.Guest)
	step("")
	exec("INSERT INTO camp_people VALUES(1,'participant','{}',false,NULL)")
	step("POST " + path + "/" + m.Participant)
	step("")
	exec("UPDATE users SET role='staff'; UPDATE camp_people SET kind='staff',departments='{GROUP}'")
	status = 503
	step("POST " + path + "/" + m.Mentor)
	status = 200
	step("")
	exec("UPDATE line_rich_menu_state SET retry_at=now(); UPDATE camp_people SET departments='{ACTIVITY}'")
	step("POST " + path + "/" + m.Activity)
	if err := s.Refresh(ctx, []string{testSubject}); err != nil {
		t.Fatal(err)
	}
	step("POST " + path + "/" + m.Activity)
	exec("UPDATE camp_people SET suspended=true")
	step("DELETE " + path)
	exec("UPDATE camp_people SET suspended=false; UPDATE users SET role='admin'")
	step("POST " + path + "/" + m.Admin)
	exec("UPDATE users SET line_user_id='detached:1' WHERE id=1")
	step("DELETE " + path)
	step("")
}
