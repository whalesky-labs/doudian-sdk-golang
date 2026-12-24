package spi_test

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	doudian "github.com/whalesky-labs/doudian-sdk-golang"
	"github.com/whalesky-labs/doudian-sdk-golang/spi"
)

func TestSPI(t *testing.T) {
	service := doudian.NewClient("sample-app", "sample-signing-key").SPI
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
		p, err := service.TopupQuery(r)
		if err != nil || p.OuterOrderID != "42" || p.TradeOrderNo == nil || *p.TradeOrderNo != "x&y" {
			t.Fatal("invalid SPI request", err)
		}
		q.Set("param_json", `{"outer_order_id":"41"}`)
		r = httptest.NewRequest("GET", "/spi?"+q.Encode(), nil)
		if _, err := service.TopupQuery(r); !errors.Is(err, spi.ErrSignature) {
			t.Fatal("accepted modified parameters")
		}
	}
	raw, err := json.Marshal(spi.Response[spi.TopupQueryResult]{Data: &spi.TopupQueryResult{SellerOrderStatus: "SUCCESS"}})
	if err != nil || !strings.Contains(string(raw), `"seller_order_status":"SUCCESS"`) {
		t.Fatal("invalid SPI response")
	}
}
