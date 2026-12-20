package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"testing"
	"time"
)

func TestCampBurst(t *testing.T) {
	if os.Getenv("RUN_LOAD_TEST") != "1" {
		t.Skip("local load only")
	}
	f := setup(t)
	f.exec(`WITH created AS (INSERT INTO users(line_user_id,role) SELECT 'load'||i,CASE WHEN i<=97 THEN 'participant' ELSE 'staff' END FROM generate_series(1,218) i RETURNING id,role,line_user_id)
 INSERT INTO camp_people(kind,code,profile,group_id,user_id,linked_at)
 SELECT role,CASE WHEN role='participant' THEN 'N' ELSE 'P' END || (500+substr(line_user_id,5)::int), '{}',CASE WHEN role='participant' THEN $1::uuid END,id,now() FROM created`, f.group)
	rows, err := f.pool.Query(t.Context(), "SELECT id FROM users WHERE line_user_id LIKE 'load%'")
	if err != nil {
		t.Fatal(err)
	}
	var tokens []string
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		token, _, err := f.tokens.Issue(id, 1)
		if err != nil {
			t.Fatal(err)
		}
		tokens = append(tokens, token)
	}
	if len(tokens) != 218 {
		t.Fatal(rows.Err(), len(tokens))
	}
	for _, path := range []string{"/announcements", "/scoreboard"} {
		start := make(chan struct{})
		results := make(chan time.Duration, len(tokens))
		for _, token := range tokens {
			req := httptest.NewRequest("GET", path, nil)
			req.AddCookie(&http.Cookie{Name: session.CookieName, Value: token})
			go func() {
				<-start
				now := time.Now()
				resp, err := f.app.Test(req, fiber.TestConfig{Timeout: 30 * time.Second})
				if err != nil {
					t.Error(err)
				} else {
					resp.Body.Close()
					if resp.StatusCode != 200 {
						t.Errorf("%s %d", path, resp.StatusCode)
					}
				}
				results <- time.Since(now)
			}()
		}
		close(start)
		var times []time.Duration
		for range tokens {
			times = append(times, <-results)
		}
		sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
		t.Log(path, len(times), "p95", times[207], "max", times[217])
	}
}
func TestLineStatusAccess(t *testing.T) {
	f := setup(t)
	f.call(f.participant, "GET", "/admin/line/status", "", 403)
	f.call(f.admin, "GET", "/admin/line/status", "", 200)
}
