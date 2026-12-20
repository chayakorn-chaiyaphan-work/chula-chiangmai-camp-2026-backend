package camp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	img "image"
	"image/jpeg"
	"io"
	"math/rand"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// Use isolated files instead of a production bucket. Optional latency models a remote PUT.
type loadFiles struct {
	dir   string
	delay time.Duration
}

func (s loadFiles) Put(ctx context.Context, key, _ string, b []byte) error {
	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return os.WriteFile(filepath.Join(s.dir, filepath.Base(key)), b, 0600)
}
func (s loadFiles) Get(_ context.Context, key string) ([]byte, error) {
	return os.ReadFile(filepath.Join(s.dir, filepath.Base(key)))
}
func (s loadFiles) Delete(_ context.Context, key string) error {
	return os.Remove(filepath.Join(s.dir, filepath.Base(key)))
}

func TestCampMixedLoad(t *testing.T) {
	if os.Getenv("RUN_LOAD_TEST") != "1" {
		t.Skip("isolated load only")
	}
	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil || u.Hostname() != "127.0.0.1" {
		t.Fatal("local PostgreSQL required")
	}
	store := loadFiles{dir: t.TempDir()}
	if v := os.Getenv("LOAD_PUT_DELAY"); v != "" {
		store.delay, err = time.ParseDuration(v)
		if err != nil {
			t.Fatal(err)
		}
	}
	f := setupWithLegacy(t, false, store)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- f.app.Listener(listener, fiber.ListenConfig{DisableStartupMessage: true}) }()
	client := &http.Client{Timeout: 45 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 218}}
	base := "http://" + listener.Addr().String()
	t.Cleanup(func() {
		client.CloseIdleConnections()
		if err := f.app.Shutdown(); err != nil {
			t.Error(err)
		}
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	f.exec("DELETE FROM camp_people WHERE code='N010'")
	f.exec("UPDATE groups SET code='G01' WHERE id=$1", f.group)
	f.exec("INSERT INTO groups(code,name,created_by) SELECT 'G'||lpad(i::text,2,'0'),'Group '||i,$1 FROM generate_series(2,10)i", f.admin)
	f.exec(`WITH created AS (
 INSERT INTO users(line_user_id,role) SELECT 'load'||i,CASE WHEN i<97 THEN 'participant' WHEN i<215 THEN 'staff' ELSE 'admin' END FROM generate_series(0,217)i RETURNING id,line_user_id)
 INSERT INTO camp_people(kind,code,profile,group_id,user_id,linked_at,departments)
 SELECT CASE WHEN i<97 THEN 'participant' ELSE 'staff' END,CASE WHEN i<97 THEN 'N' ELSE 'P' END||(500+i), jsonb_build_object('firstName','ชื่อ'||i,'nickname','ทดสอบ'||i),
 CASE WHEN i<127 THEN g.id END,c.id,now(),CASE WHEN i>=97 AND i<127 THEN ARRAY['GROUP'] ELSE '{}'::text[] END
 FROM (SELECT id,substr(line_user_id,5)::int i FROM created)c JOIN groups g ON g.code='G'||lpad((1+i%10)::text,2,'0')`)
	f.exec(`WITH a AS (INSERT INTO activities(name,starts_at,ends_at,status,created_by)
 SELECT 'Slot '||i,now()+i*interval '1 hour',now()+(i+1)*interval '1 hour','published',$1 FROM generate_series(1,73)i RETURNING id)
 INSERT INTO schedule_details(activity_id,camp_day) SELECT id,1 FROM a`, f.admin)
	var acts []string
	for i := 0; i < 11; i++ {
		a := f.call(f.admin, "POST", "/staff/special-activities", fmt.Sprintf(`{"title":"Photo %d","points":15,"durationMinutes":60,"evidenceTypes":["IMAGE"]}`, i), 201).(object)
		path := "/special-activities/" + a["id"].(string)
		f.call(f.admin, "POST", "/staff"+path+"/open", "", 200)
		acts = append(acts, path)
	}
	rows, err := f.pool.Query(t.Context(), "SELECT id FROM users WHERE line_user_id LIKE 'load%' ORDER BY substr(line_user_id,5)::int")
	if err != nil {
		t.Fatal(err)
	}
	var tokens []string
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		tok, _, err := f.tokens.Issue(id, 1)
		if err != nil {
			t.Fatal(err)
		}
		tokens = append(tokens, tok)
	}
	if rows.Err() != nil || len(tokens) != 218 {
		t.Fatal(rows.Err(), len(tokens))
	}
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	p, err := w.CreateFormFile("images", "load.jpg")
	if err != nil {
		t.Fatal(err)
	}
	im := img.NewRGBA(img.Rect(0, 0, 1280, 960))
	rand.New(rand.NewSource(1)).Read(im.Pix)
	if err = jpeg.Encode(p, im, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	t.Logf("users=%d dbPool=%d body=%d PUT delay=%s", len(tokens), f.pool.Config().MaxConns, body.Len(), store.delay)
	type result struct {
		name     string
		status   int
		duration time.Duration
		bad      bool
	}
	for phase := 0; phase < 6; phase++ {
		start := make(chan struct{})
		ch := make(chan result, len(tokens))
		for i, tok := range tokens {
			name, path := "activity", "/special-activities"
			switch phase {
			case 0:
				if i >= 97 {
					name, path = "search", "/directory"
				} else {
					name, path = "group", "/groups/me"
				}
			case 1:
				if i >= 97 {
					name, path = "schedule", "/schedule"
				} else {
					name, path = "detail", acts[0]
				}
			case 3, 4:
				if i < 97 {
					name, path = "upload", acts[i/10]+"/submissions"
					if phase == 4 {
						name, path = "same-activity", acts[10]+"/submissions"
					}
				} else if i%2 == 0 {
					name, path = "search", "/directory"
				} else {
					name, path = "schedule", "/schedule"
				}
			case 5:
				name, path = "ranking", "/scoreboard"
			}
			go func() {
				<-start
				begin := time.Now()
				upload := name == "upload" || name == "same-activity"
				req, _ := http.NewRequest("GET", base+path, nil)
				if upload {
					req, _ = http.NewRequest("POST", base+path, bytes.NewReader(body.Bytes()))
					req.Header.Set("Content-Type", w.FormDataContentType())
				}
				if name == "search" {
					req.Header.Set("X-Roster-Search", url.PathEscape(fmt.Sprintf("ทดสอบ%d", i%10)))
				}
				req.AddCookie(&http.Cookie{Name: session.CookieName, Value: tok})
				resp, err := client.Do(req)
				r := result{name: name, bad: true}
				if err == nil {
					raw, e := io.ReadAll(resp.Body)
					resp.Body.Close()
					r.status = resp.StatusCode
					ok := resp.StatusCode == 200 && !upload || upload && resp.StatusCode == 201 || name == "same-activity" && resp.StatusCode == 409 && bytes.Contains(raw, []byte("ALREADY_SUBMITTED"))
					r.bad = e != nil || !ok || !json.Valid(raw)
					if name == "search" && !bytes.Contains(raw, []byte(fmt.Sprintf("ทดสอบ%d", i%10))) {
						r.bad = true
					}
					if name == "schedule" && bytes.Count(raw, []byte("Slot ")) != 73 {
						r.bad = true
					}
				}
				r.duration = time.Since(begin)
				ch <- r
			}()
		}
		begin := time.Now()
		close(start)
		times := map[string][]time.Duration{}
		counts := map[int]int{}
		bad := 0
		for range tokens {
			r := <-ch
			counts[r.status]++
			times[r.name] = append(times[r.name], r.duration)
			if r.bad {
				bad++
			}
		}
		t.Logf("phase=%d elapsed=%v status=%v errors=%d", phase, time.Since(begin), counts, bad)
		for k, s := range times {
			sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
			t.Logf("%s n=%d p50=%v p95=%v max=%v", k, len(s), s[(len(s)-1)/2], s[(95*len(s)-1)/100], s[len(s)-1])
		}
		if bad > 0 || phase == 4 && (counts[409] != 87 || counts[201] != 10) {
			t.Fail()
		}
	}
	var submitted, images, pairs int
	if err = f.pool.QueryRow(t.Context(), "select count(*),count(distinct (activity_id,group_id)),(select count(*) from evidence_images) from submissions").Scan(&submitted, &pairs, &images); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(store.dir)
	if err != nil || len(files) != 107 || submitted != 107 || pairs != 107 || images != 107 {
		t.Fatal(err, len(files), submitted, pairs, images)
	}
	t.Log("verified 107 submissions, unique group/activity pairs and image files")
}
