package camp

import (
	"bytes"
	"github.com/xuri/excelize/v2"
	img "image"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"testing"
)

func (f *fixture) upload(user, path string, status int) object {
	f.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	check := func(err error) {
		if err != nil {
			f.t.Fatal(err)
		}
	}
	if path == "/admin/imports/preview" {
		check(w.WriteField("type", "participants"))
		part, err := w.CreateFormFile("file", "people.xlsx")
		check(err)
		book := excelize.NewFile()
		defer book.Close()
		headers := columns("participants")
		row := []string{"N100", "A", "B", "Test", "123", "Contact", "456", "", "none", "", "", "", "G", "School", "Grade"}
		check(book.SetSheetRow("Sheet1", "A1", &headers))
		check(book.SetSheetRow("Sheet1", "A2", &row))
		row[0], row[1] = "", "Auto"
		check(book.SetSheetRow("Sheet1", "A3", &row))
		row[0], row[1] = "N001", "Explicit"
		check(book.SetSheetRow("Sheet1", "A4", &row))
		check(book.Write(part))
	} else {
		part, err := w.CreateFormFile("images", "test.png")
		check(err)
		check(png.Encode(part, img.NewRGBA(img.Rect(0, 0, 2, 2))))
	}
	check(w.Close())
	req := httptest.NewRequest("POST", path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return f.send(user, req, status).(object)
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
