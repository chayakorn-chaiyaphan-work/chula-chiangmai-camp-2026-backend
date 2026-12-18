package line

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MenuSync reads committed accounts only. Preview sessions never select a menu.
type MenuSync struct {
	Pool   *pgxpool.Pool
	Client *Client
	Menus  Menus
}

type menuChange struct {
	subject, target string
	revision        int64
}

// Include former subjects to revoke their personal menu after detachment.
// A missing state for a guest means LINE already serves the default.
const menuAccounts = `WITH accounts AS (
 SELECT u.line_user_id AS subject, u.role, p.kind, p.departments,
 u.is_active AND NOT coalesce(p.suspended,false) AND p.purged_at IS NULL AS enabled,
 s.closed_at IS NOT NULL AS closed
 FROM users u CROSS JOIN camp_settings s LEFT JOIN camp_people p ON p.user_id=u.id
 WHERE u.line_user_id ~ '^U[0-9a-f]{32}$'
 UNION ALL SELECT 'all','','','{}',false,false
)
SELECT subject,coalesce(role,''),coalesce(kind,''),coalesce(departments,'{}'),
 coalesce(enabled,false),coalesce(closed,false),applied,coalesce(revision,0)
FROM accounts FULL JOIN line_rich_menu_state USING(subject)
WHERE (retry_at IS NULL OR retry_at<=now())
 AND (NOT $1::boolean OR role='admin' OR pilot)
ORDER BY subject='all' DESC,subject`

func (s *MenuSync) changes(ctx context.Context) ([]menuChange, error) {
	rows, err := s.Pool.Query(ctx, menuAccounts, s.Menus.AdminOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pending []menuChange
	for rows.Next() {
		var a account
		var applied *string
		var rev int64
		if err := rows.Scan(&a.subject, &a.role, &a.kind, &a.departments, &a.enabled, &a.closed, &applied, &rev); err != nil {
			return nil, err
		}
		target := s.Menus.target(a)
		if s.Menus.AdminOnly && a.role != "admin" {
			// Revoke a pilot assignment if the tester loses admin access.
			target = ""
		}
		if a.subject == "all" {
			target = s.Menus.Guest
		}
		if (applied != nil && *applied == target) || (target == "" && rev == 0) {
			continue
		}
		pending = append(pending, menuChange{a.subject, target, rev})
	}
	return pending, rows.Err()
}

// Claim briefly across replicas without holding a connection during LINE I/O.
// On failure the lease expires, and the next pass re-reads the current role.
func (s *MenuSync) apply(ctx context.Context, c menuChange) error {
	var rev int64
	err := s.Pool.QueryRow(ctx, `INSERT INTO line_rich_menu_state AS st(subject,revision,retry_at,pilot)
 VALUES ($1,1,now()+interval '1 minute',$3)
 ON CONFLICT(subject) DO UPDATE SET revision=st.revision+1,retry_at=excluded.retry_at,applied=NULL,pilot=excluded.pilot
 WHERE st.revision=$2 AND st.retry_at<=now() RETURNING revision`, c.subject, c.revision, s.Menus.AdminOnly).Scan(&rev)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = s.Client.setMenu(ctx, c.subject, c.target); err != nil {
		return err
	}
	if c.target == "" {
		_, err = s.Pool.Exec(ctx, "DELETE FROM line_rich_menu_state WHERE subject=$1 AND revision=$2", c.subject, rev)
	} else {
		_, err = s.Pool.Exec(ctx, "UPDATE line_rich_menu_state SET applied=$3,retry_at='-infinity' WHERE subject=$1 AND revision=$2", c.subject, rev, c.target)
	}
	return err
}

func (s *MenuSync) Refresh(ctx context.Context, subjects []string) error {
	_, err := s.Pool.Exec(ctx, `UPDATE line_rich_menu_state SET applied=NULL,revision=revision+1,retry_at='-infinity' WHERE subject=ANY($1::text[]) AND subject<>'all'`, subjects)
	return err
}

func (s *MenuSync) Run(ctx context.Context, report func(error)) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		changes, err := s.changes(ctx)
		if err != nil {
			report(err)
		}
		for _, c := range changes {
			if ctx.Err() != nil {
				return
			}
			if err := s.apply(ctx, c); err != nil {
				report(err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
