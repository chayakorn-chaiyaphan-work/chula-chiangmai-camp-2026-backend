package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"time"
)

func settings(r *request) (any, error) {
	if r.Method() == "POST" {
		var b struct{ Confirm string }
		if response.DecodeJSON(r, &b) != nil || b.Confirm != "ปิดค่าย26" {
			return nil, invalid("confirm")
		}
		if err := r.exec(`UPDATE camp_settings SET closed_at=coalesce(closed_at,now()),
 settings=CASE WHEN closed_at IS NULL THEN settings || jsonb_build_object('retentionDueAt',now()+make_interval(days=>(settings->>'personalDataRetentionDays')::int))
 ELSE settings END`); err != nil {
			return nil, err
		}
	}
	if r.Method() == "PATCH" {
		var fields object
		if err := response.DecodeJSON(r, &fields); err != nil {
			return nil, err
		}
		for k, v := range fields {
			switch k {
			case "campName", "emergencyPhone", "emergencyPhone2":
				if _, ok := v.(string); !ok {
					return nil, invalid(k)
				}
			case "startsOn", "endsOn":
				if _, err := time.Parse(time.DateOnly, text(fields, k)); err != nil {
					return nil, invalid(k)
				}
			case "checkinRoundsPerDay", "personalDataRetentionDays":
				n, ok := v.(float64)
				if !ok || n != float64(int(n)) || n < 1 || n > 36500 {
					return nil, invalid(k)
				}
			case "scoresLocked", "scoreboardVisible":
				if _, ok := v.(bool); !ok {
					return nil, invalid(k)
				}
			case "features":
				flags, ok := v.(map[string]any)
				if !ok {
					return nil, invalid(k)
				}
				for _, flag := range flags {
					if _, ok := flag.(bool); !ok {
						return nil, invalid(k)
					}
				}
			default:
				return nil, invalid(k)
			}
		}
		if err := r.exec(`UPDATE camp_settings SET settings = settings || $1::jsonb || jsonb_build_object('features',settings->'features'||coalesce($1::jsonb->'features','{}'::jsonb))`, fields); err != nil {
			return nil, err
		}
	}
	result, err := r.one(`SELECT (settings-'lastClosedRound')||jsonb_build_object('closedAt',closed_at) FROM camp_settings`)
	if err == nil && text(result, "endsOn") != "" && text(result, "startsOn") > text(result, "endsOn") {
		return nil, invalid("endsOn")
	}
	return result, err
}
