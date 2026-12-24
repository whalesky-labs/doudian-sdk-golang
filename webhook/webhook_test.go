package webhook_test

import (
	"crypto/md5"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	doudian "github.com/whalesky-labs/doudian-sdk-golang"
	"github.com/whalesky-labs/doudian-sdk-golang/webhook"
)

func TestWebhook(t *testing.T) {
	service := doudian.NewClient("sample-app", "sample-signing-key").Webhook
	const body = `[{"event":"verify_webhook"},{"msg_id":123456789012345678901234,"tag":101,"data":"{&quot;id&quot;:42}"}]` + "\n"
	r := httptest.NewRequest("POST", "/callback", strings.NewReader(body))
	sig := fmt.Sprintf("%x", md5.Sum([]byte("sample-app"+body+"sample-signing-key")))
	r.Header.Set("app-id", "sample-app")
	r.Header.Set("event-sign", sig)
	messages, err := service.Parse(r)
	if err != nil || len(messages) != 2 || !messages[0].IsVerification() || messages[1].MessageID != "123456789012345678901234" || string(messages[1].Data) != `{"id":42}` {
		t.Fatal("invalid callback", err)
	}
	if err := service.Verify("sample-app", sig, []byte(strings.TrimSpace(body))); !errors.Is(err, webhook.ErrSignature) {
		t.Fatal("accepted modified body")
	}
	if err := service.Verify("other", sig, []byte(body)); !errors.Is(err, webhook.ErrSignature) {
		t.Fatal("accepted different application")
	}
	r.Header.Add("event-sign", sig)
	if _, err := service.Parse(r); !errors.Is(err, webhook.ErrSignature) {
		t.Fatal("accepted duplicate signature")
	}
}
