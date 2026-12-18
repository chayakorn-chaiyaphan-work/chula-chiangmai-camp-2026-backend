package line

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPublishMenu(t *testing.T) {
	const id = "richmenu-aaaaaaaabbbbbbbbccccccccdddddddd"
	const spec = `{"name":"camp"}`
	for _, mode := range []string{"fresh", "resume", "existing", "wrongOA"} {
		t.Run(mode, func(t *testing.T) {
			client := NewClient("", "token")
			creates, uploads := 0, 0
			client.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.Header.Get("Authorization") != "Bearer token" {
					t.Fatal("missing auth")
				}
				body, status := "{}", 200
				switch r.Method + " " + r.URL.String() {
				case "GET " + botAPI + "/info":
					body = `{"basicId":"@camp"}`
				case "POST " + botAPI + "/richmenu/validate":
				case "GET " + botAPI + "/richmenu/list":
					if mode != "fresh" {
						body = `{"richmenus":[{"name":"camp","richMenuId":"` + id + `"}]}`
					}
				case "POST " + botAPI + "/richmenu":
					creates++
					body = `{"richMenuId":"` + id + `"}`
				case "GET " + menuDataAPI + id + "/content":
					if mode == "resume" {
						status = 404
					}
				case "POST " + menuDataAPI + id + "/content":
					uploads++
					if r.Header.Get("Content-Type") != "image/png" {
						t.Fatal("missing mime")
					}
				default:
					t.Fatal(r.URL)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			oa := "@camp"
			if mode == "wrongOA" {
				oa = "@other"
			}
			got, err := client.PublishMenu(t.Context(), oa, []byte(spec), "image/png", []byte("image"))
			if mode == "wrongOA" {
				if err == nil || creates+uploads != 0 {
					t.Fatal("OA guard failed")
				}
				return
			}
			if err != nil || got != id || (creates == 1) != (mode == "fresh") || (uploads == 1) != (mode != "existing") {
				t.Fatal(got, err, creates, uploads)
			}
		})
	}
}
