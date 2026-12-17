package camp

import "testing"

func TestStaffLinkRequest(t *testing.T) {
	f := setup(t)
	f.exec(`INSERT INTO camp_people(kind,code,profile,departments,account_role) VALUES('staff','P080','{"nickname":"Staff","phone":"private","firstName":"private"}','{REGISTRATION}','admin')`)
	const body = `{"code":"p080"}`
	f.call(f.participant, "POST", "/link/confirm", body, 409)
	p := f.call(f.participant, "POST", "/link/preview", body, 200).(object)
	if len(p) != 2 || p["maskedCode"] != "P**0" || p["nickname"] != "Staff" {
		t.Fatal(p)
	}
	me := f.call(f.participant, "POST", "/link/confirm", body, 200).(object)
	if me["linked"] != false || me["pendingStaffCode"] != "P080" || me["user"].(object)["role"] != "participant" {
		t.Fatal(me)
	}
	f.call(f.participant, "GET", "/admin/groups", "", 403)
	f.call(f.participant, "POST", "/link/confirm", body, 409)
	f.exec("UPDATE camp_people SET suspended=true WHERE code='P080'")
	f.call(f.participant, "POST", "/link/preview", body, 404)
	if f.call(f.participant, "GET", "/me", "", 200).(object)["pendingStaffCode"] != nil {
		t.Fatal("stale request")
	}
}

func TestReviewStaff(t *testing.T) {
	for _, role := range []string{"staff", "admin"} {
		t.Run(role, func(t *testing.T) {
			f := setup(t)
			f.exec(`INSERT INTO camp_people(kind,code,profile,departments,account_role) VALUES('staff','P080','{"nickname":"Test"}','{REGISTRATION}',$1)`, role)
			const path = "/admin/link-requests"
			f.call(f.participant, "GET", path, "", 403)
			for _, decision := range []string{"reject", "approve"} {
				const body = `{"code":"P080"}`
				f.call(f.participant, "POST", "/link/preview", body, 200)
				me := f.call(f.participant, "POST", "/link/confirm", body, 200).(object)
				row := f.call(f.admin, "GET", path, "", 200).([]any)[0].(object)
				id := row["id"].(string)
				if me["staffRequestRef"] != id[:8] || row["role"] != role {
					t.Fatal(row)
				}
				url := path + "/" + id + "/"
				f.call(f.participant, "POST", url+decision, "", 403)
				f.call(f.admin, "POST", url+decision, "", 204)
				f.call(f.admin, "POST", url+"approve", "", 404)
				if len(f.call(f.admin, "GET", path, "", 200).([]any)) != 0 {
					t.Fatal("not cleared")
				}
			}
			var actual string
			if err := f.pool.QueryRow(t.Context(), `SELECT role FROM users JOIN camp_people ON users.id=user_id WHERE code='P080'`).Scan(&actual); err != nil || actual != role {
				t.Fatal(err, actual)
			}
		})
	}
}
