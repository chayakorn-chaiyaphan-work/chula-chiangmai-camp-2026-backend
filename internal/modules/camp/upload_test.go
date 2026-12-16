package camp

import (
	"bytes"
	"github.com/xuri/excelize/v2"
	img "image"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"strconv"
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
		row := []string{"N100", "A", "B", "Test", "123", "Contact", "456", "", "none", "", "", "", "G", "School", "Grade"}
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
		if path == "/admin/map" {
			field = "image"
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
	if f.call(f.participant, "GET", "/map", "", 200).(object)["imageUrl"] != nil {
		t.Fatal("unexpected map")
	}
	f.upload(f.participant, "/admin/map", 403)
	f.call(f.admin, "POST", "/admin/map", "{}", 422)
	first := f.upload(f.admin, "/admin/map", 200)
	next := f.upload(f.admin, "/admin/map", 200)
	if first["imageUrl"] == next["imageUrl"] {
		t.Fatal("unchanged map URL")
	}
	if f.call(f.participant, "GET", "/map", "", 200).(object)["imageUrl"] != next["imageUrl"] {
		t.Fatal("missing map")
	}
	f.call(f.participant, "DELETE", "/admin/map", "", 403)
	f.call(f.admin, "DELETE", "/admin/map", "", 204)
	f.call(f.participant, "GET", "/map/image", "", 404)
}
func TestMentorPreview(t *testing.T) {
	f := setup(t)
	const path = "/admin/imports/preview"
	a := []string{"P001", "A", "B", "Mentor", "123", "Contact", "456", "", "none", "nuts", "", "", "G", "Science", "2", "GROUP"}
	b := append([]string(nil), a...)
	b[0] = "P002"
	p := f.upload(f.admin, path, 200, a, b)
	if p["toCreate"] != float64(1) || p["errors"].([]any)[0].(object)["field"] != "groupCode" {
		t.Fatal(p)
	}
	f.call(f.admin, "POST", "/admin/imports/"+p["importId"].(string)+"/commit", "", 200)
	a[9], a[12] = "", ""
	p = f.upload(f.admin, path, 200, b, a)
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
