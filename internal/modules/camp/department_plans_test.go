package camp

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"testing"
)

func TestDepartmentSchedule(t *testing.T) {
	f := setup(t)
	f.exec(`INSERT INTO camp_people(kind,code,user_id,departments,profile) VALUES('staff','P100',$1,'{GROUP,PR}','{}')`, f.admin)
	f.exec(`WITH a AS (INSERT INTO activities(name,starts_at,ends_at,created_by,status) VALUES('slot',now(),now()+interval '1 hour',$1,'published') RETURNING id)
 INSERT INTO schedule_details(activity_id,camp_day,department_plans) SELECT id,1,'{"GROUP":{"detail":"team"},"PR":{"main":true},"AV":{"detail":"hidden"}}' FROM a`, f.admin)
	f.call(f.participant, "GET", "/schedule", "", 403)
	got := f.call(f.admin, "GET", "/schedule", "", 200).([]any)[0].(object)["departmentPlans"].(object)
	if len(got) != 2 || got["GROUP"].(object)["detail"] != "team" || got["PR"].(object)["main"] != true {
		t.Fatal(got)
	}
}

func TestLocalDepartmentWorkbook(t *testing.T) {
	data, err := os.ReadFile("../../../rawfile/ap-review/AP.json")
	if os.IsNotExist(err) {
		t.Skip("local workbook only")
	}
	if err != nil {
		t.Fatal(err)
	}
	rows, err := readPlans(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 73 || rows[68].Plans["WELFARE"].Welfare != "ทำงาน" || rows[68].Plans["WELFARE"].Supply != "เตรียมงาน" {
		t.Fatal("workbook mismatch")
	}
	f := setup(t)
	original, err := os.ReadFile("../../../rawfile/CUCM26 Main AP - Main (1).csv")
	if err != nil {
		t.Fatal(err)
	}
	send := func(name string, data []byte, apply string, status int) any {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		file, _ := w.CreateFormFile("file", name)
		file.Write(data)
		w.Close()
		req := httptest.NewRequest("POST", "/admin/activities/import?apply="+apply, &buf)
		req.Header.Set("Content-Type", w.FormDataContentType())
		return f.send(f.admin, req, status)
	}
	send("main.csv", original, "true", 200)
	f.exec("UPDATE activities SET status='published'")
	f.exec(`INSERT INTO camp_people(kind,code,user_id,departments,profile) VALUES('staff','P100',$1,'{GROUP,WELFARE}','{}')`, f.admin)
	var bad struct {
		Events []map[string]any `json:"events"`
	}
	if err = json.Unmarshal(data, &bad); err != nil {
		t.Fatal(err)
	}
	bad.Events[72]["old"] = "unmatched"
	broken, _ := json.Marshal(bad)
	send("AP.json", broken, "true", 422)
	for i, apply := range []string{"false", "true", "true"} {
		result := send("AP.json", data, apply, 200).(object)
		if result["skipped"] != []float64{0, 0, 73}[i] {
			t.Fatal("unexpected skipped count", result["skipped"])
		}
	}
	f.exec("UPDATE users SET role='staff' WHERE id=$1", f.admin)
	list := f.call(f.admin, "GET", "/schedule", "", 200).([]any)
	if len(list) != 73 {
		t.Fatal(len(list))
	}
	for _, v := range list {
		if len(v.(object)["departmentPlans"].(object)) != 2 {
			t.Fatal("missing department")
		}
	}

	for code := range rows[0].Plans {
		f.exec("UPDATE camp_people SET departments=ARRAY[$1::text] WHERE user_id=$2", code, f.admin)
		items := f.call(f.admin, "GET", "/schedule", "", 200).([]any)
		if len(items) != 73 {
			t.Fatal(code)
		}
		for _, v := range items {
			plans := v.(object)["departmentPlans"].(object)
			if len(plans) != 1 || plans[code] == nil {
				t.Fatal(code)
			}
		}

	}
}
