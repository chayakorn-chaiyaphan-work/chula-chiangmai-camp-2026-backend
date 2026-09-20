package line

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func TestVerifyIDToken(t *testing.T) {
	client := NewClient("channel-123", "access-token")
	client.httpClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.String() != verifyIDTokenURL {
			t.Fatalf("URL = %s", request.URL)
		}
		if err := request.ParseForm(); err != nil {
			t.Fatalf("ParseForm() error = %v", err)
		}
		if request.Form.Get("client_id") != "channel-123" || request.Form.Get("id_token") != "token-value" {
			t.Fatalf("form = %v", request.Form)
		}
		payload, _ := json.Marshal(Identity{
			Subject: "U123", Audience: "channel-123", Issuer: "https://access.line.me",
			ExpiresAt: time.Now().Add(time.Minute).Unix(), Name: "Test User",
		})
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(payload)))}, nil
	})}

	identity, err := client.VerifyIDToken(context.Background(), "token-value")
	if err != nil {
		t.Fatalf("VerifyIDToken() error = %v", err)
	}
	if identity.Subject != "U123" || identity.Name != "Test User" {
		t.Fatalf("identity = %+v", identity)
	}
}

func TestVerifyIDTokenRejectsWrongAudience(t *testing.T) {
	client := NewClient("expected-channel", "access-token")
	client.httpClient = &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		payload, _ := json.Marshal(Identity{
			Subject: "U123", Audience: "other-channel", Issuer: "https://access.line.me",
			ExpiresAt: time.Now().Add(time.Minute).Unix(),
		})
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(payload)))}, nil
	})}

	if _, err := client.VerifyIDToken(context.Background(), "token-value"); err != ErrInvalidIDToken {
		t.Fatalf("error = %v, want ErrInvalidIDToken", err)
	}
}

func TestSendTextChunksRecipients(t *testing.T) {
	requests := 0
	client := NewClient("channel", "access-token")
	client.httpClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requests++
		if request.Header.Get("Authorization") != "Bearer access-token" {
			t.Fatalf("Authorization = %q", request.Header.Get("Authorization"))
		}
		if request.Header.Get("X-Line-Retry-Key") == "" {
			t.Fatal("missing X-Line-Retry-Key")
		}
		var payload struct {
			To []string `json:"to"`
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if len(payload.To) > maxMulticastSize {
			t.Fatalf("recipient count = %d", len(payload.To))
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})}

	recipients := make([]string, 501)
	for index := range recipients {
		recipients[index] = "U" + strconv.Itoa(index+1)
	}
	if err := client.SendText(context.Background(), recipients, "hello", "announcement-id"); err != nil {
		t.Fatalf("SendText() error = %v", err)
	}
	if requests != 2 {
		t.Fatalf("requests = %d, want 2", requests)
	}
}

func TestSendTextRetriesServerErrorWithSameKey(t *testing.T) {
	requests := 0
	retryKey := ""
	client := NewClient("channel", "access-token")
	client.httpClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requests++
		if retryKey == "" {
			retryKey = request.Header.Get("X-Line-Retry-Key")
		} else if request.Header.Get("X-Line-Retry-Key") != retryKey {
			t.Fatal("retry changed X-Line-Retry-Key")
		}
		status := http.StatusInternalServerError
		if requests == 2 {
			status = http.StatusConflict
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})}

	if err := client.SendText(context.Background(), []string{"U1"}, "hello", "announcement-id"); err != nil {
		t.Fatalf("SendText() error = %v", err)
	}
	if requests != 2 {
		t.Fatalf("requests = %d, want 2", requests)
	}
}
