package main

import (
	"context"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/line"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type incident struct {
	failures, successes int
	key                 string
	sent                bool
}

func (i *incident) observe(healthy bool) bool {
	if healthy {
		i.failures = 0
		i.successes++
		if i.successes >= 2 {
			*i = incident{}
		}
		return false
	}
	i.successes = 0
	i.failures++
	if i.failures < 3 || i.sent {
		return false
	}
	if i.key == "" {
		i.key = uuid.NewString()
	}
	return i.failures%3 == 0
}

func healthy(origin string) bool {
	client := &http.Client{Timeout: 7 * time.Second}
	for path, marker := range map[string]string{"/": "<html", "/api/ready": "ready"} {
		res, err := client.Get(origin + path)
		if err != nil {
			return false
		}
		b, err := io.ReadAll(io.LimitReader(res.Body, 65536))
		res.Body.Close()
		if err != nil || res.StatusCode != 200 || !strings.Contains(string(b), marker) {
			return false
		}
	}
	return true
}

func admins(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	rows, err := pool.Query(ctx, `SELECT DISTINCT u.line_user_id FROM users u LEFT JOIN camp_people p ON p.user_id=u.id
 WHERE u.role='admin' AND u.is_active AND NOT coalesce(p.suspended,false) AND p.purged_at IS NULL
 AND u.line_user_id ~ '^U[0-9a-f]{32}$' ORDER BY u.line_user_id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func runMonitor() {
	origin := strings.TrimRight(os.Getenv("SITE_ORIGIN"), "/")
	token := os.Getenv("LINE_CHANNEL_ACCESS_TOKEN")
	if !strings.HasPrefix(origin, "https://") || token == "" {
		log.Fatal("missing monitor configuration")
	}
	cfg, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("invalid db config")
	}
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeDescribeExec
	cfg.MaxConns = 1
	cfg.MinConns = 0
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		log.Fatal("monitor pool error")
	}
	defer pool.Close()
	client := line.NewClient("", token)
	var state incident
	var last []string
	var checked time.Time
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for ; ; <-ticker.C {
		ok := healthy(origin)
		alert := state.observe(ok)
		if !ok {
			log.Printf("health check failed (%d)", state.failures)
		}
		if !alert && time.Since(checked) < time.Minute {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		ids, err := admins(ctx, pool)
		cancel()
		if err == nil {
			last = ids
			checked = time.Now()
		} else {
			log.Print("admin lookup unavailable")
		}
		if ok && !state.sent {
			log.Printf("healthy, eligible admins=%d", len(last))
		}
		if !alert || len(last) == 0 || time.Since(checked) > 5*time.Minute {
			continue
		}
		ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
		err = client.SendText(ctx, last, "CUCM 26 ตรวจพบว่าเว็บหรือ API ไม่พร้อมใช้งานต่อเนื่อง กรุณาตรวจสอบ "+origin, state.key)
		cancel()
		state.sent = err == nil
		log.Printf("outage alert accepted=%t", state.sent)
	}
}
