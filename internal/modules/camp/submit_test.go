package camp

import (
	"context"
	"testing"
	"time"
)

type interveningStore struct {
	*testStore
	beforeSave func(context.Context) error
}

func (s *interveningStore) Put(ctx context.Context, key, mime string, data []byte) error {
	if err := s.beforeSave(ctx); err != nil {
		return err
	}
	return s.testStore.Put(ctx, key, mime, data)
}

func TestSubmissionRechecksAfterUpload(t *testing.T) {
	for _, tc := range []struct {
		name, sql string
		status    int
	}{
		{"activity closed", "UPDATE special_activities SET closes_at=now()", 409},
		{"suspended", "UPDATE camp_people SET suspended=true", 404},
		{"moved", "WITH g AS (INSERT INTO groups(code,name,created_by) SELECT 'G02','Other',created_by FROM groups RETURNING id) UPDATE camp_people SET group_id=(SELECT id FROM g)", 409},
		{"session revoked", "UPDATE users SET session_version=session_version+1 WHERE role='participant'", 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &interveningStore{testStore: &testStore{data: map[string][]byte{}}}
			f := setupWithLegacy(t, false, s)
			f.exec("UPDATE camp_people SET user_id=$1", f.participant)
			a := f.call(f.admin, "POST", "/staff/special-activities", `{"title":"Photo","points":1,"durationMinutes":10,"evidenceTypes":["IMAGE"]}`, 201).(object)
			path := "/special-activities/" + a["id"].(string)
			f.call(f.admin, "POST", "/staff"+path+"/open", "", 200)
			s.beforeSave = func(ctx context.Context) error {
				if f.pool.Stat().AcquiredConns() != 0 {
					t.Error("connection held during PUT")
				}
				ctx, cancel := context.WithTimeout(ctx, time.Second)
				defer cancel()
				_, err := f.pool.Exec(ctx, tc.sql)
				return err
			}
			f.upload(f.participant, path+"/submissions", tc.status)
			var count int
			if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM submissions").Scan(&count); err != nil || count != 0 || len(s.data) != 0 {
				t.Fatal(err, count, len(s.data))
			}
		})
	}
}
