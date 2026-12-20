package camp

import "testing"

func TestContactDeadline(t *testing.T) {
	f := setup(t)
	check := func(phone bool) {
		t.Helper()
		if err := f.api.clearDueContacts(t.Context()); err != nil {
			t.Fatal(err)
		}
		var got bool
		if err := f.pool.QueryRow(t.Context(), `SELECT profile ? 'phone' FROM camp_people WHERE profile->>'nickname'='Tester'`).Scan(&got); err != nil || got != phone {
			t.Fatal(got, err)
		}
	}
	check(true)
	f.call(f.admin, "POST", "/admin/camp/close", `{"confirm":"ปิดค่าย26"}`, 200)
	check(true)
	f.exec(`UPDATE camp_settings SET closed_at=now()-interval '31 days',settings=settings||jsonb_build_object('retentionDueAt',now()-interval '1 hour')`)
	check(false)
	check(false)
}
