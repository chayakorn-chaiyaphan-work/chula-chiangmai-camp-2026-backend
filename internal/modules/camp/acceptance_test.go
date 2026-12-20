package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContactNumbers(t *testing.T) {
	for raw, want := range map[string]string{"": "", "081-234-5678": "0812345678", "+66812345678": "0812345678", "(02) 123 4567": "021234567"} {
		if got, ok := normalizePhone(raw); !ok || got != want {
			t.Errorf("%q: %q", raw, got)
		}
	}
	for _, raw := range []string{"123", "abc", "---", "08123456789"} {
		if _, ok := normalizePhone(raw); ok {
			t.Errorf("accepted %q", raw)
		}
	}
}

func TestPreviewAndFaculty(t *testing.T) {
	f := setup(t)
	const path = "/admin/checkins/preview"
	const code = `{"code":"N010"}`
	f.call(f.participant, "POST", path, code, 403)
	p := f.call(f.admin, "POST", path, code, 200).(object)
	if p["nickname"] != "Tester" {
		t.Fatal(p)
	}
	f.call(f.admin, "POST", "/admin/checkin-rounds", `{"label":"Test","campDay":1}`, 201)
	f.call(f.admin, "POST", "/admin/checkins", `{"code":"N010","expectedPersonId":"other"}`, 409)
	f.call(f.admin, "POST", "/admin/checkins", `{"code":"N010","expectedPersonId":"`+p["id"].(string)+`"}`, 201)
	url := "/admin/faculty-results/" + p["id"].(string)
	f.call(f.admin, "PUT", url, `{"faculty1":" Test "}`, 200)
	f.call(f.admin, "PUT", url, `{"faculty1":"   "}`, 200)
	var count int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM faculty_results").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	f.call(f.admin, "POST", "/admin/preview-log/enter/participant", "{}", 204)
}

func TestSwapAtFullCapacity(t *testing.T) {
	f := setup(t)
	f.exec("INSERT INTO groups(code,name,created_by) VALUES('H','Other',$1)", f.admin)
	f.exec(`INSERT INTO camp_people(kind,code,group_id,departments,profile) SELECT 'staff','P00'||n,id,ARRAY['GROUP'],'{}' FROM groups CROSS JOIN generate_series(1,6) n WHERE code=CASE WHEN n<4 THEN 'G' ELSE 'H' END`)
	var a, b string
	if err := f.pool.QueryRow(t.Context(), "SELECT (SELECT id::text FROM camp_people WHERE code='P001'),(SELECT id::text FROM camp_people WHERE code='P004')").Scan(&a, &b); err != nil {
		t.Fatal(err)
	}
	f.call(f.admin, "PUT", "/admin/groups/"+f.group+"/mentor", `{"replaceId":"`+a+`","userId":"`+b+`"}`, 200)
	var ok bool
	if err := f.pool.QueryRow(t.Context(), `SELECT count(*)=2 FROM camp_people p JOIN groups g ON g.id=p.group_id WHERE (p.code,g.code) IN (('P001','H'),('P004','G'))`).Scan(&ok); err != nil || !ok {
		t.Fatal(err, ok)
	}
}

func TestDraftPublishWithoutDelivery(t *testing.T) {
	f := setup(t)
	f.api.LineDelivery = true
	path := "/admin/announcements"
	f.exec("UPDATE camp_people SET user_id=$1 WHERE code='N010'", f.participant)
	f.call(f.participant, "POST", path+"/audience", `{"audience":"all"}`, 403)
	for audience, want := range map[string]float64{"participants": 1, "staff": 0, "all": 1} {
		got := f.call(f.admin, "POST", path+"/audience", `{"audience":"`+audience+`"}`, 200).(object)
		if got["count"] != want || got["enabled"] != true {
			t.Fatal(got)
		}
	}
	d := f.call(f.admin, "POST", path, `{"title":"Draft","audience":"all","status":"draft","sendLine":false}`, 201).(object)
	f.call(f.admin, "PATCH", path+"/"+d["id"].(string), `{"message":"Now live","status":"published","pinned":true,"sendLine":false}`, 200)
	f.call(f.admin, "POST", path, `{"title":"New","message":"Later","audience":"all","sendLine":false}`, 201)
	posts := f.call(f.admin, "GET", path, "", 200).([]any)
	if posts[0].(object)["id"] != d["id"] {
		t.Fatal("pinned order")
	}
	var n int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM line_outbox").Scan(&n); err != nil || n != 0 {
		t.Fatal(err, n)
	}
}

func TestAdminReports(t *testing.T) {
	f := setup(t)
	for i, kind := range []string{"meals", "medical", "roster", "scores", "checkins"} {
		url := "/admin/reports/" + kind
		f.call(f.participant, "GET", url+"?format=json", "", 403)
		f.call(f.admin, "GET", url+"?format=json", "", 200)
		paths := []string{url + "?format=xlsx"}
		if i == 0 {
			for _, kind := range []string{"participants", "staff", "faculty_results", "groups"} {
				paths = append(paths, "/admin/imports/template?type="+kind)
			}
		}
		for _, path := range paths {
			req := httptest.NewRequest("GET", path, nil)
			token, _, err := f.tokens.Issue(uuid.MustParse(f.admin), 1)
			if err != nil {
				t.Fatal(err)
			}
			req.AddCookie(&http.Cookie{Name: session.CookieName, Value: token})
			res, err := f.app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			book, err := excelize.OpenReader(res.Body)
			res.Body.Close()
			if err != nil || res.StatusCode != 200 {
				t.Fatal(path, res.StatusCode, err)
			}
			book.Close()
		}
	}
}
