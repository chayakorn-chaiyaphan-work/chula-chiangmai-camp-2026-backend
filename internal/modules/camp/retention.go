package camp

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"time"
)

// A previously closed camp without an explicit deadline is never scheduled retroactively.
func (api *API) clearDueContacts(ctx context.Context) error {
	tx, err := api.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var due bool
	err = tx.QueryRow(ctx, `SELECT true FROM camp_settings WHERE closed_at IS NOT NULL
 AND (settings->>'retentionDueAt')::timestamptz <= now()
 AND (settings->>'retentionDueAt')::timestamptz >= closed_at + interval '1 day'
 AND NOT (settings ? 'retentionCompletedAt') FOR UPDATE SKIP LOCKED`).Scan(&due)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	// Keep identity, membership, attendance and score history. Legacy columns require nonempty values.
	for _, q := range []string{
		`UPDATE camp_people SET profile=profile-ARRAY['phone','emergencyContactName','emergencyContactPhone','foodAllergies','drugAllergies','medicalConditions','dietType','dietaryRequirements','otherInformation']::text[]`,
		`UPDATE participants SET phone='-',emergency_contact_name='-',emergency_contact_phone='-',medical_notes='',food_allergies='',dietary_requirements=''`,
		`UPDATE staff_profiles SET contact_channels=coalesce((SELECT jsonb_agg(c) FROM jsonb_array_elements(contact_channels) c WHERE c->>'type' IS DISTINCT FROM 'phone'),'[]'),food_allergies='',dietary_requirements='',other_information=''`,
		`UPDATE camp_imports SET rows='[]' WHERE rows<>'[]'::jsonb`,
		`UPDATE camp_settings SET settings=settings || jsonb_build_object('retentionCompletedAt',now())`,
	} {
		if _, err = tx.Exec(ctx, q); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (api *API) RunRetention(ctx context.Context, onError func(error)) {
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := api.clearDueContacts(ctx); err != nil && ctx.Err() == nil {
				onError(err)
			}
		}
	}
}
