package doudian_test

import (
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/whalesky-labs/doudian-sdk-golang/spi"
	"github.com/whalesky-labs/doudian-sdk-golang/webhook"
)

func TestWebhook(t *testing.T) {
	c := fixture(nil)
	const body = `[{"event":"verify_webhook"},{"msg_id":123456789012345678901234,"tag":101,"data":"{&quot;id&quot;:42}"}]` + "\n"
	r := httptest.NewRequest("POST", "/callback", strings.NewReader(body))
	sig := fmt.Sprintf("%x", md5.Sum([]byte("sample-app"+body+"sample-signing-key")))
	r.Header.Set("app-id", "sample-app")
	r.Header.Set("event-sign", sig)
	messages, err := c.Webhook.Parse(r)
	if err != nil || len(messages) != 2 || !messages[0].IsVerification() || messages[1].MessageID != "123456789012345678901234" || string(messages[1].Data) != `{"id":42}` {
		t.Fatal("invalid callback", err)
	}
	if err := c.Webhook.Verify("sample-app", sig, []byte(strings.TrimSpace(body))); !errors.Is(err, webhook.ErrSignature) {
		t.Fatal("accepted modified body")
	}
	if err := c.Webhook.Verify("other", sig, []byte(body)); !errors.Is(err, webhook.ErrSignature) {
		t.Fatal("accepted different application")
	}
	r.Header.Add("event-sign", sig)
	if _, err := c.Webhook.Parse(r); !errors.Is(err, webhook.ErrSignature) {
		t.Fatal("accepted duplicate signature")
	}
}

func TestSPI(t *testing.T) {
	c := fixture(nil)
	const body = `{"trade_order_no":"x&y","outer_order_id":"42"}`
	for _, tc := range []struct{ method, field, value string }{
		{"hmac-sha256", "sign_v2", "6f5bedece7f48b8585a62ef4bee6bfd8e35d77ceb7f386580276b8bfd2048dd9"},
		{"hmac-sha256", "sign", "cdb6ceefa5b1389e407568e699743d0d6b90857c298a32ea177abf7830d885ec"},
		{"md5", "sign", "5e2084d730866390b4557a0e4f217c39"},
	} {
		q := url.Values{"app_key": {"sample-app"}, "sign_method": {tc.method}, "timestamp": {"1700000000"}, tc.field: {tc.value}}
		if tc.method == "md5" {
			q.Set("param_json", body)
		}
		r := httptest.NewRequest("POST", "/spi?"+q.Encode(), strings.NewReader(body))
		p, err := c.SPI.TopupQuery(r)
		if err != nil || p.OuterOrderID != "42" || p.TradeOrderNo == nil || *p.TradeOrderNo != "x&y" {
			t.Fatal("invalid SPI request", err)
		}
		q.Set("param_json", `{"outer_order_id":"41"}`)
		r = httptest.NewRequest("GET", "/spi?"+q.Encode(), nil)
		if _, err := c.SPI.TopupQuery(r); !errors.Is(err, spi.ErrSignature) {
			t.Fatal("accepted modified parameters")
		}
	}
	raw, err := json.Marshal(spi.Response[spi.TopupQueryResult]{Data: &spi.TopupQueryResult{SellerOrderStatus: "SUCCESS"}})
	if err != nil || !strings.Contains(string(raw), `"seller_order_status":"SUCCESS"`) {
		t.Fatal("invalid SPI response")
	}
}
