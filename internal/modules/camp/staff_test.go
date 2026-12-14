package camp

import "testing"

func TestDirectory(t *testing.T) {
	f := setup(t)
	f.call(f.participant, "GET", "/directory", "", 403)
	f.call(f.admin, "GET", "/staff/home", "", 200)
	f.call(f.admin, "GET", "/schedule", "", 200)
	person := f.call(f.admin, "GET", "/directory", "", 200).(object)["items"].([]any)[0].(object)
	if person["phone"] != nil {
		t.Fatal("private field in list")
	}
	f.call(f.admin, "GET", "/directory/participants/"+person["id"].(string), "", 200)
}
