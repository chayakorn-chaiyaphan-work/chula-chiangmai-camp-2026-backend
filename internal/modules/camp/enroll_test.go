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
	run("registration-admin", subject, f.group, "reject")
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
	f.exec("INSERT INTO users(line_user_id) VALUES('reg-user')")
	if err := conn.QueryRow(ctx, "SELECT id::text FROM users WHERE line_user_id='reg-user'").Scan(&f.participant); err != nil {
		t.Fatal(err)
	}
	var rid string
	if err := conn.QueryRow(ctx, "INSERT INTO camp_people(code,profile,kind,departments) VALUES('P002','{}','staff','{REGISTRATION}') RETURNING id::text").Scan(&rid); err != nil {
		t.Fatal(err)
	}
	run("staff", "reg-user", rid, "reject")
	run("registration-admin", "wrong", rid, "reject")
	run("registration-admin", "reg-user", rid, "assigned")
	run("registration-admin", "reg-user", rid, "unchanged")
	var admin bool
	if err := conn.QueryRow(ctx, "SELECT u.role='admin' AND p.account_role='admin' FROM users u JOIN camp_people p ON u.id=p.user_id WHERE p.id=$1", rid).Scan(&admin); err != nil || !admin {
		t.Fatal("admin role missing", err)
	}
	run("chair-admin", "reg-user", rid, "reject")
	f.exec("INSERT INTO users(line_user_id) VALUES('chair-user')")
	if err := conn.QueryRow(ctx, "SELECT id::text FROM users WHERE line_user_id='chair-user'").Scan(&f.participant); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow(ctx, "INSERT INTO camp_people(code,profile,kind,departments) VALUES('P003','{}','staff','{CHAIR}') RETURNING id::text").Scan(&rid); err != nil {
		t.Fatal(err)
	}
	run("registration-admin", "chair-user", rid, "reject")
	run("staff", "chair-user", rid, "reject")
	run("chair-admin", "wrong", rid, "reject")
	run("chair-admin", "chair-user", rid, "assigned")
	run("chair-admin", "chair-user", rid, "unchanged")
	if err := conn.QueryRow(ctx, "SELECT u.role='admin' AND p.account_role='admin' FROM users u JOIN camp_people p ON u.id=p.user_id WHERE p.id=$1", rid).Scan(&admin); err != nil || !admin {
		t.Fatal("chair role missing", err)
	}
}
