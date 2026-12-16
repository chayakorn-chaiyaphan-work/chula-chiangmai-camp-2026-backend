package camp

import (
	"os"
	"testing"
)

func TestOperatorEnrollment(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	conn, err := f.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	script, err := os.ReadFile("../../../deploy/enroll.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = conn.Exec(ctx, string(script)); err != nil {
		t.Fatal(err)
	}
	run := func(op, subject string, roster any, want string) {
		t.Helper()
		var got string
		err := conn.QueryRow(ctx, "SELECT pg_temp.camp_enroll($1,$2,$3,$4)", op, f.participant, subject, roster).Scan(&got)
		if want == "reject" {
			if err == nil {
				t.Fatal("unexpected grant")
			}
			return
		}
		if err != nil || got != want {
			t.Fatalf("%s %s %v", op, got, err)
		}
	}
	const subject = "test-participant"
	run("bootstrap", subject, nil, "reject")
	run("recover", "wrong", nil, "reject")
	f.exec("INSERT INTO camp_people(id,code,profile,kind,departments) VALUES($1,'P001','{}','staff','{GROUP,ACTIVITY}')", f.group)
	run("staff", "wrong", f.group, "reject")
	run("staff", subject, f.group, "assigned")
	run("staff", subject, f.group, "unchanged")
	run("recover", subject, nil, "reject")
	f.call(f.participant, "GET", "/me", "", 401)
	f.call(f.admin, "POST", "/admin/users/"+f.participant+"/unlink-line", "", 200)
	run("staff", subject, f.group, "reject")
	var count int
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM camp_audit WHERE action='enroll.staff'").Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	f.exec("UPDATE users SET is_active=false WHERE id=$1", f.admin)
	f.exec("INSERT INTO users(line_user_id) VALUES('operator-new')")
	if err := conn.QueryRow(ctx, "SELECT id::text FROM users WHERE line_user_id='operator-new'").Scan(&f.participant); err != nil {
		t.Fatal(err)
	}
	run("bootstrap", "operator-new", nil, "assigned")
	run("bootstrap", "operator-new", nil, "unchanged")
	run("disable-admin", "operator-new", nil, "reject")
	oldAdmin := f.participant
	f.exec("INSERT INTO users(line_user_id) VALUES('operator-recovery')")
	if err := conn.QueryRow(ctx, "SELECT id::text FROM users WHERE line_user_id='operator-recovery'").Scan(&f.participant); err != nil {
		t.Fatal(err)
	}
	run("recover", "operator-recovery", nil, "assigned")
	f.participant = oldAdmin
	run("disable-admin", "operator-new", nil, "disabled")
	run("recover", "operator-new", nil, "reject")
}
