package camp

import "testing"

func TestResultRelease(t *testing.T) {
	f := setup(t)
	f.exec("UPDATE camp_people SET user_id=$1", f.participant)
	f.exec(`INSERT INTO faculty_results(person_id,results) SELECT id,'{"faculty1":"  "}' FROM camp_people`)
	summary := f.call(f.admin, "GET", "/admin/faculty-results?has=missing", "", 200).(object)["summary"].(object)
	if summary["withResults"] != float64(0) || summary["missing"] != float64(1) {
		t.Fatal(summary)
	}
	row := f.call(f.admin, "GET", "/admin/faculty-results", "", 200).(object)["items"].([]any)[0].(object)
	f.call(f.admin, "PUT", "/admin/faculty-results/"+row["participant"].(object)["id"].(string), `{"faculty1":"Test"}`, 200)
	path := "/me/faculty-results"
	if _, ok := f.call(f.participant, "GET", path, "", 200).(object)["results"]; ok {
		t.Fatal("early disclosure")
	}
	f.call(f.admin, "POST", "/admin/faculty-reveal/now", "", 200)
	if f.call(f.participant, "GET", path, "", 200).(object)["results"].(object)["faculty1"] != "Test" {
		t.Fatal("missing result")
	}
}
