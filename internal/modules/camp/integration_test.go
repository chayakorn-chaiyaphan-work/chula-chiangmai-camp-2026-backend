package camp

import (
	"bytes"
	"context"
	"encoding/json"
	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/auth"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	api                       *API
	t                         *testing.T
	pool                      *pgxpool.Pool
	app                       *fiber.App
	tokens                    *auth.TokenManager
	admin, participant, group string
}

func (f *fixture) exec(sql string, args ...any) {
	f.t.Helper()
	if _, err := f.pool.Exec(f.t.Context(), sql, args...); err != nil {
		f.t.Fatal(err)
	}
}
func setup(t *testing.T) *fixture {
	return setupWithLegacy(t, false)
}
func setupWithLegacy(t *testing.T, upgrade bool, stores ...EvidenceStore) *fixture {
	if os.Getenv("RUN_DATABASE_INTEGRATION_TEST") != "1" {
		t.Skip("test postgres required")
	}
	ctx := t.Context()
	cfg, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	schema := "camp_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeDescribeExec
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{nil, t, pool, fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler}), auth.NewTokenManager([]byte("integration test key"), time.Hour), uuid.NewString(), uuid.NewString(), uuid.NewString()}
	f.exec("CREATE SCHEMA " + schema)
	t.Cleanup(func() {
		defer pool.Close()
		_, err := pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		if err != nil {
			t.Error(err)
		}
	})
	paths, _ := filepath.Glob("../../../migrations/*.up.sql")
	for _, path := range paths {
		if upgrade && strings.HasPrefix(filepath.Base(path), "000004_") {
			f.exec("INSERT INTO users(line_user_id,role) VALUES('legacy','participant')")
			f.exec("INSERT INTO participants(user_id,first_name,last_name,nickname,phone,faculty,academic_year,emergency_contact_name,emergency_contact_phone) SELECT id,'First','Last','Legacy','123','Test',1,'Contact','456' FROM users WHERE line_user_id='legacy'")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		f.exec(string(data))
	}
	f.exec("INSERT INTO users(id,line_user_id,role) VALUES($1,'test-admin','admin'),($2,'test-participant','participant')", f.admin, f.participant)
	f.exec("INSERT INTO groups(id,code,name,created_by) VALUES($1,'G','Test',$2)", f.group, f.admin)
	f.exec(`INSERT INTO camp_people(kind,code,profile,group_id) VALUES('participant','N010','{"nickname":"Tester","phone":"private"}',$1)`, f.group)
	user := f.app.Group("", middleware.Authenticate(f.tokens, store.New(pool)))
	admin := user.Group("/admin", middleware.RequireAdmin)
	api := API{Pool: pool, Tokens: f.tokens, Cookies: session.NewCookieManager(false)}
	if len(stores) > 0 {
		api.Evidence = stores[0]
	}
	f.api = &api
	api.Register(user, admin)
	return f
}
func (f *fixture) call(user, method, path, body string, status int) any {
	f.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	return f.send(user, req, status)
}
func (f *fixture) send(user string, req *http.Request, status int) any {
	f.t.Helper()
	token, _, err := f.tokens.Issue(uuid.MustParse(user), 1)
	if err != nil {
		f.t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: session.CookieName, Value: token})
	res, err := f.app.Test(req)
	if err != nil {
		f.t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode != status {
		f.t.Fatalf("%s %s: %d %s", req.Method, req.URL.Path, res.StatusCode, data)
	}
	if status == 204 {
		return nil
	}
	var env object
	if err = json.Unmarshal(data, &env); err != nil {
		f.t.Fatal(err)
	}
	return env["data"]
}
func TestUpgrade(t *testing.T) {
	f := setupWithLegacy(t, true)
	var code string
	err := f.pool.QueryRow(t.Context(), "SELECT code FROM camp_people p JOIN users u ON p.user_id=u.id WHERE u.line_user_id='legacy' AND p.profile->>'nickname'='Legacy'").Scan(&code)
	if err != nil || !codePattern.MatchString(code) {
		t.Fatal(code, err)
	}
}
func TestPreviewLimitAllowsConfirmation(t *testing.T) {
	f := setup(t)
	body := `{"code":"N010"}`
	for i := 0; i < 5; i++ {
		f.call(f.participant, "POST", "/link/preview", body, 200)
	}
	f.call(f.participant, "POST", "/link/preview", body, 429)
	f.call(f.participant, "POST", "/link/confirm", body, 200)
}

func TestLinkFlow(t *testing.T) {
	f := setup(t)
	f.call(f.participant, "POST", "/link/confirm", `{"code":"N010"}`, 409)
	body := `{"code":"N010"}`
	f.call(f.participant, "GET", "/scoreboard", "", 403)
	info := f.call(f.participant, "POST", "/link/preview", body, 200).(object)
	if info["phone"] != nil || info["nickname"] != "Tester" {
		t.Fatal(info)
	}
	f.call(f.participant, "POST", "/link/confirm", body, 200)
	f.call(f.participant, "POST", "/link/confirm", body, 409)
	me := f.call(f.participant, "GET", "/me", "", 200).(object)
	if me["linked"] != true || me["participant"].(object)["info"].(object)["nickname"] != "Tester" {
		t.Fatal("missing link")
	}
}
