package camp

import (
	"bytes"
	"github.com/xuri/excelize/v2"
	img "image"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func (f *fixture) upload(user, path string, status int, staff ...[]string) object {
	f.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	check := func(err error) {
		if err != nil {
			f.t.Fatal(err)
		}
	}
	if path == "/admin/imports/preview" {
		kind := "participants"
		if len(staff) > 0 {
			kind = "staff"
		}
		check(w.WriteField("type", kind))
		part, err := w.CreateFormFile("file", "people.xlsx")
		check(err)
		book := excelize.NewFile()
		defer book.Close()
		headers := columns(kind)
		row := []string{"N100", "A", "B", "Test", "0812345678", "Contact", "021234567", "", "none", "", "", "", "G", "School", "Grade"}
		check(book.SetSheetRow("Sheet1", "A1", &headers))
		if len(staff) > 0 {
			for i, person := range staff {
				check(book.SetSheetRow("Sheet1", "A"+strconv.Itoa(i+2), &person))
			}
		} else {
			check(book.SetSheetRow("Sheet1", "A2", &row))
			row[0], row[1] = "", "Auto"
			check(book.SetSheetRow("Sheet1", "A3", &row))
			row[0], row[1] = "N001", "Explicit"
			check(book.SetSheetRow("Sheet1", "A4", &row))
		}
		check(book.Write(part))
	} else {
		field := "images"
		if strings.HasPrefix(path, "/admin/map") {
			field = "image"
			check(w.WriteField("metadata", `{"title":"Test"}`))
		}
		part, err := w.CreateFormFile(field, "test.png")
		check(err)
		check(png.Encode(part, img.NewRGBA(img.Rect(0, 0, 2, 2))))
	}
	check(w.Close())
	req := httptest.NewRequest("POST", path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	data := f.send(user, req, status)
	if status >= 400 {
		return nil
	}
	return data.(object)
}
func TestCampMap(t *testing.T) {
	f := setup(t)
	f.exec("UPDATE camp_people SET user_id=$1", f.participant)
	list := func() []any { return f.call(f.participant, "GET", "/map", "", 200).(object)["items"].([]any) }
	if len(list()) != 0 {
		t.Fatal("unexpected map")
	}
	f.upload(f.participant, "/admin/map", 403)
	f.upload(f.admin, "/admin/map?category=bad", 422)
	f.call(f.admin, "POST", "/admin/map", "{}", 422)
	f.upload(f.admin, "/admin/map", 200)
	f.upload(f.admin, "/admin/map", 200)
	f.upload(f.admin, "/admin/map?category=activity", 200)
	all := f.call(f.admin, "GET", "/map", "", 200).(object)["items"].([]any)
	if len(all) != 3 {
		t.Fatal(all)
	}
	f.call(f.participant, "GET", strings.TrimPrefix(all[2].(object)["imageUrl"].(string), "/api"), "", 404)
	items := list()
	if len(items) != 2 {
		t.Fatal(items)
	}
	first := items[0].(object)
	path := "/admin/map?id=" + first["id"].(string)
	f.call(f.participant, "DELETE", path, "", 403)
	f.call(f.admin, "DELETE", "/admin/map", "", 422)
	f.call(f.admin, "DELETE", path, "", 204)
	f.call(f.participant, "GET", strings.TrimPrefix(first["imageUrl"].(string), "/api"), "", 404)
	if remaining := list(); len(remaining) != 1 || remaining[0].(object)["id"] != items[1].(object)["id"] {
		t.Fatal(remaining)
	}
}
func TestMentorPreview(t *testing.T) {
	f := setup(t)
	const path = "/admin/imports/preview"
	a := []string{"P001", "A", "B", "Mentor", "0812345678", "Contact", "021234567", "", "none", "nuts", "", "", "G", "Science", "2", "GROUP"}
	b := append([]string(nil), a...)
	b[0] = "P002"
	c, d := append([]string(nil), a...), append([]string(nil), a...)
	c[0], d[0] = "P003", "P004"
	p := f.upload(f.admin, path, 200, a, b, c, d)
	if p["toCreate"] != float64(3) || p["errors"].([]any)[0].(object)["field"] != "groupCode" {
		t.Fatal(p)
	}
	f.call(f.admin, "POST", "/admin/imports/"+p["importId"].(string)+"/commit", "", 200)
	a[9], a[12] = "", ""
	if _, err := f.pool.Exec(t.Context(), "INSERT INTO camp_people(kind,code,profile,departments,group_id) VALUES('staff','P005','{}','{GROUP}',$1)", f.group); err == nil {
		t.Fatal("fourth mentor accepted")
	}
	group := f.call(f.admin, "GET", "/admin/groups/"+f.group, "", 200).(object)
	if len(group["mentors"].([]any)) != 3 {
		t.Fatal("missing mentors")
	}
	p = f.upload(f.admin, path, 200, d, a)
	if p["toUpdate"] != float64(1) || len(p["errors"].([]any)) != 1 {
		t.Fatal(p)
	}
	f.call(f.admin, "POST", "/admin/imports/"+p["importId"].(string)+"/commit", "", 200)
	var preserved bool
	if err := f.pool.QueryRow(t.Context(), "SELECT group_id=$1 AND profile->>'foodAllergies'='nuts' FROM camp_people WHERE code='P001'", f.group).Scan(&preserved); err != nil || !preserved {
		t.Fatal(err, preserved)
	}
}
func TestExcelUpload(t *testing.T) {
	f := setup(t)
	preview := f.upload(f.admin, "/admin/imports/preview", 200)
	if preview["toCreate"] != float64(3) {
		t.Fatal(preview)
	}
	path := "/admin/imports/" + preview["importId"].(string) + "/commit"
	f.call(f.admin, "POST", path, "", 200)
	f.call(f.admin, "POST", path, "", 404)
	info := f.call(f.participant, "POST", "/link/preview", `{"code":"N002"}`, 200).(object)
	if info["firstName"] != "Auto" {
		t.Fatal(info)
	}
	f.call(f.participant, "POST", "/link/confirm", `{"code":"N100"}`, 409)
	f.call(f.participant, "POST", "/link/preview", `{"code":"N100"}`, 200)
	f.call(f.participant, "POST", "/link/confirm", `{"code":"N100"}`, 200)
	again := f.upload(f.admin, "/admin/imports/preview", 200)
	if again["toUpdate"] != float64(3) {
		t.Fatal(again)
	}
	f.exec("UPDATE camp_people SET code='N500' WHERE code='N100'")
	f.call(f.admin, "POST", "/admin/imports/"+again["importId"].(string)+"/commit", "", 409)
	if len(f.upload(f.admin, "/admin/imports/preview", 200)["errors"].([]any)) != 1 {
		t.Fatal("retired code accepted")
	}
}

func TestCSVGroupImport(t *testing.T) {
	f := setup(t)
	preview := func(data string) object {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		if err := w.WriteField("type", "groups"); err != nil {
			t.Fatal(err)
		}
		part, err := w.CreateFormFile("file", "groups.csv")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = part.Write([]byte("\ufeffcode,name,color\r\n" + data)); err != nil {
			t.Fatal(err)
		}
		if err = w.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/admin/imports/preview", &buf)
		req.Header.Set("Content-Type", w.FormDataContentType())
		return f.send(f.admin, req, 200).(object)
	}
	a := preview("001,กลุ่มหนึ่ง,#ff00ff\n001,duplicate,\nG,existing,\n")
	if a["toCreate"] != float64(1) || len(a["errors"].([]any)) != 2 {
		t.Fatal(a)
	}
	stale := preview("002,second,\n001,first,\n")
	commit := func(p object, status int) {
		f.call(f.admin, "POST", "/admin/imports/"+p["importId"].(string)+"/commit", "", status)
	}
	commit(a, 200)
	commit(a, 404)
	commit(stale, 409)
	var ok bool
	if err := f.pool.QueryRow(t.Context(), "SELECT EXISTS(SELECT FROM groups WHERE code='001' AND name='กลุ่มหนึ่ง') AND NOT EXISTS(SELECT FROM groups WHERE code='002')").Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
}
