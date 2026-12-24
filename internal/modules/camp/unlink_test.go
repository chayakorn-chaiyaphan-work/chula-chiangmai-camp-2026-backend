package camp

import (
	"testing"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/google/uuid"
)

func TestUnlinkFromParticipantDetail(t *testing.T) {
	f := setup(t)
	var person string
	if err := f.pool.QueryRow(t.Context(), "SELECT id::text FROM camp_people WHERE code='N010'").Scan(&person); err != nil {
		t.Fatal(err)
	}
	f.exec("UPDATE users SET picture_url='https://example.com/photo.jpg' WHERE id=$1", f.participant)
	linkedPhoto := "https://example.com/photo.jpg"
	editor := func() string {
		row := f.call(f.admin, "GET", "/admin/users?type=participant&filter=all", "", 200).([]any)[0].(object)
		want := ""
		if row["lineLinked"] == true {
			want = linkedPhoto
		}
		if row["pictureUrl"] != want {
			t.Fatal("account photo does not follow LINE link")
		}
		if row["id"] != person {
			t.Fatal("participant list did not return roster ID")
		}
		return "/admin/participants/" + row["id"].(string)
	}
	detail := func() object {
		return f.call(f.admin, "GET", editor(), "", 200).(object)
	}
	link := func(user string) {
		for _, step := range []string{"preview", "confirm"} {
			f.call(user, "POST", "/link/"+step, `{"code":"N010"}`, 200)
		}
	}
	editor()
	link(f.participant)
	f.call(f.admin, "PATCH", editor(), `{"nickname":"Updated"}`, 200)
	p := detail()
	if p["nickname"] != "Updated" {
		t.Fatal("edit did not reach linked participant")
	}
	if p["id"] != person || p["linkedUserId"] != f.participant || p["lineLinkedAt"] == nil {
		t.Fatal("missing account identifier")
	}
	path := "/admin/users/" + p["linkedUserId"].(string) + "/unlink-line"
	f.call(f.participant, "POST", path, "", 403)
	f.call(f.admin, "POST", path, "", 200)
	f.call(f.participant, "GET", "/me", "", 401)
	if p = detail(); p["linkedUserId"] != nil || p["lineLinkedAt"] != nil || p["camperCode"] != "N010" {
		t.Fatal("incorrect state after unlink")
	}
	second := uuid.NewString()
	f.exec("INSERT INTO users(id,line_user_id,role) VALUES($1,'second-line','participant')", second)
	link(second)
	linkedPhoto = ""
	f.call(f.admin, "POST", path, "", 404)
	if detail()["linkedUserId"] != second {
		t.Fatal("stale request affected the new account")
	}
}

func TestReuseDetachedLineIdentity(t *testing.T) {
	for _, scenario := range []string{"return-directly", "switch-code-then-return"} {
		t.Run(scenario, func(t *testing.T) {
			f := setup(t)
			f.exec(`INSERT INTO camp_people(kind,code,profile) VALUES ('participant','N011','{"nickname":"Other"}')`)
			login := func(subject string) string {
				t.Helper()
				u, err := store.New(f.pool).UpsertLineUser(t.Context(), store.UpsertLineUserParams{LineUserID: subject})
				if err != nil || !u.IsActive {
					t.Fatalf("login failed for %s: %v", subject, err)
				}
				return u.ID.String()
			}
			link := func(user, code string) {
				t.Helper()
				for _, step := range []string{"preview", "confirm"} {
					f.call(user, "POST", "/link/"+step, `{"code":"`+code+`"}`, 200)
				}
				var owner string
				if err := f.pool.QueryRow(t.Context(), "SELECT user_id::text FROM camp_people WHERE code=$1", code).Scan(&owner); err != nil || owner != user {
					t.Fatalf("wrong account for %s: %v", code, err)
				}
			}
			unlink := func(user string) {
				f.call(f.admin, "POST", "/admin/users/"+user+"/unlink-line", "", 200)
				f.call(user, "GET", "/me", "", 401)
			}
			const lineA = "test-participant"
			a := login(lineA)
			link(a, "N010")
			unlink(a)
			b := login("line-b")
			link(b, "N010")
			if scenario == "switch-code-then-return" {
				a = login(lineA)
				link(a, "N011")
				unlink(b)
				f.call(a, "POST", "/link/preview", `{"code":"N010"}`, 409)
				unlink(a)
			} else {
				unlink(b)
			}
			link(login(lineA), "N010")
		})
	}
}
