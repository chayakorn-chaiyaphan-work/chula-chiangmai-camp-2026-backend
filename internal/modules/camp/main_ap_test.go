package camp

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestMainAPImport(t *testing.T) {
	f := setup(t)
	f.exec("UPDATE camp_people SET user_id=$1", f.participant)
	data, err := os.ReadFile("../../../rawfile/CUCM26 Main AP - Main.csv")
	if os.IsNotExist(err) {
		data = []byte("วันที่,,,,,กิจกรรม,,,,\n25 ธันวาคม 2569,9:45,-,,,Test,,กิจกรรม,พี่กลุ่ม,\n")
	} else if err != nil {
		t.Fatal(err)
	}
	send := func(apply string) object {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		file, _ := w.CreateFormFile("file", "main.csv")
		file.Write(data)
		w.Close()
		req := httptest.NewRequest("POST", "/admin/activities/import?apply="+apply, &buf)
		req.Header.Set("Content-Type", w.FormDataContentType())
		return f.send(f.admin, req, 200).(object)
	}
	count := send("false")["total"].(float64)
	list := func() []any { return f.call(f.admin, "GET", "/admin/activities", "", 200).([]any) }
	if len(list()) != 0 {
		t.Fatal("dry run changed schedule")
	}
	if send("true")["skipped"] != float64(0) || len(list()) != int(count) {
		t.Fatal("import failed")
	}
	if send("true")["skipped"] != count || len(list()) != int(count) {
		t.Fatal("duplicates")
	}
	if len(f.call(f.admin, "GET", "/schedule", "", 200).([]any)) != 0 {
		t.Fatal("draft visible")
	}
	id := list()[0].(object)["id"].(string)
	f.call(f.admin, "PATCH", "/admin/activities/"+id, `{"status":"published"}`, 200)
	f.upload(f.admin, "/admin/map?category=activity", 200)
	m := f.call(f.admin, "GET", "/map", "", 200).(object)["items"].([]any)[0].(object)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("metadata", `{"title":"Shared","staffOnly":false,"activityIds":["`+id+`"]}`)
	mw.Close()
	req := httptest.NewRequest("POST", "/admin/map?category=activity&id="+m["id"].(string), &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	saved := f.send(f.admin, req, 200).(object)["items"].([]any)[0].(object)
	if saved["activityIds"].([]any)[0] != id {
		t.Fatal("missing link")
	}
	public := f.call(f.participant, "GET", "/map", "", 200).(object)["items"].([]any)[0].(object)
	if public["title"] != "Shared" || len(public["activityIds"].([]any)) != 0 {
		t.Fatal("incorrect public projection")
	}
}

func TestMainAPFile(t *testing.T) {
	f, err := os.Open("../../../rawfile/CUCM26 Main AP - Main.csv")
	if os.IsNotExist(err) {
		t.Skip("local AP only")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := readAP(f)
	if err != nil {
		t.Fatal(err)
	}
	counts := [4]int{}
	open := 0
	for _, r := range rows {
		counts[r.Day]++
		if r.OpenEnd {
			open++
		}
	}
	if counts != [4]int{17, 29, 19, 8} || open != 4 {
		t.Fatal(counts, open)
	}
}
func TestMainAPTime(t *testing.T) {
	const head = "วันที่,,,,,กิจกรรม,,,,\n"
	const line = "25 ธันวาคม 2569,9:45,10:15:00,,,Test,,กิจกรรม,พี่กลุ่ม,\n"
	rows, err := readAP(strings.NewReader(head + line))
	if err != nil || len(rows) != 1 || rows[0].Day != 0 || len(rows[0].Departments) != 2 {
		t.Fatal(rows, err)
	}
	for _, bad := range []string{line + line, strings.Replace(line, "9:45", "12:00", 1), strings.Replace(line, "กิจกรรม", "???", 1)} {
		if _, err := readAP(strings.NewReader(head + bad)); err == nil {
			t.Fatal("invalid row accepted")
		}
	}
}
