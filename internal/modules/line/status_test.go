package line

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestStatusReadsOnly(t *testing.T) {
	c := NewClient("", "fixture")
	replies := map[string]string{"/v2/bot/info": `{"basicId":"@demo","displayName":"Demo"}`, "/v2/bot/message/quota": `{"type":"limited","value":300}`, "/v2/bot/message/quota/consumption": `{"totalUsage":1}`}
	c.httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != "GET" || r.URL.Host != "api.line.me" || replies[r.URL.Path] == "" {
			t.Fatal(r.Method, r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(replies[r.URL.Path]))}, nil
	})}
	result, err := c.Status(t.Context())
	if err != nil || result.(map[string]any)["connected"] != true {
		t.Fatal(result, err)
	}
	replies["/v2/bot/message/quota"] = "{}"
	result, err = c.Status(t.Context())
	if err != nil || result.(map[string]any)["connected"] != false {
		t.Fatal(result, err)
	}
}
