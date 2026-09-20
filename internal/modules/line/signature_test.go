package line

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

func TestVerifySignature(t *testing.T) {
	body := []byte(`{"events":[]}`)
	mac := hmac.New(sha256.New, []byte("channel-secret"))
	_, _ = mac.Write(body)
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	if !VerifySignature("channel-secret", body, signature) {
		t.Fatal("expected valid signature")
	}
	if VerifySignature("wrong-secret", body, signature) {
		t.Fatal("expected invalid signature")
	}
	if VerifySignature("channel-secret", body, "not-base64") {
		t.Fatal("expected malformed signature to fail")
	}
}
