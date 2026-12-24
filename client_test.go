package doudian_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	doudian "github.com/whalesky-labs/doudian-sdk-golang"
	"github.com/whalesky-labs/doudian-sdk-golang/services/aftersale"
	"github.com/whalesky-labs/doudian-sdk-golang/services/order"
	"github.com/whalesky-labs/doudian-sdk-golang/services/product"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func reply(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}
}
func fixture(transport roundTrip) *doudian.Client {
	return doudian.NewClient("sample-app", "sample-signing-key", doudian.WithHTTPClient(&http.Client{Transport: transport}))
}

func TestOrderRequests(t *testing.T) {
	const longID = "987654321098765432109876"
	var path, body, data string
	c := fixture(func(r *http.Request) (*http.Response, error) {
		raw, err := io.ReadAll(r.Body)
		q := r.URL.Query()
		if err != nil || r.Method != "POST" || r.URL.Scheme != "https" || r.URL.Host != "openapi-fxg.jinritemai.com" || r.URL.Path != path || r.Header.Get("Content-Type") != "application/json" || string(raw) != body {
			t.Fatalf("invalid request for %s", path)
		}
		if q.Get("app_key") != "sample-app" || q.Get("access_token") != "sample/+&" || q.Get("method") != strings.ReplaceAll(path[1:], "/", ".") || q.Get("sign_method") != "hmac-sha256" || len(q.Get("sign")) != 64 || q.Get("v") != "2" {
			t.Fatal("invalid signed query")
		}
		return reply(`{"code":"10000","data":` + data + `}`), nil
	})
	path = "/order/searchList"
	body = `{"create_time_end":1700000003,"create_time_start":1700000000,"page":0,"size":50}`
	data = `{"shop_order_list":[{"order_id":987654321098765432109876},{"order_id":"00042"}],"total":2}`
	page, err := c.Order.SearchList(t.Context(), "sample/+&", &order.SearchListParams{
		Page: 0, Size: 50, CreateTimeStart: doudian.Ptr(int64(1700000000)), CreateTimeEnd: doudian.Ptr(int64(1700000003)),
	})
	if err != nil || len(page.ShopOrderList) != 2 || page.ShopOrderList[0].OrderID != longID || page.ShopOrderList[1].OrderID != "00042" {
		t.Fatal("lost order IDs", err)
	}
	path = "/order/orderDetail"
	body = `{"shop_order_id":"987654321098765432109876"}`
	data = `{"shop_order_detail":{"order_id":987654321098765432109876}}`
	detail, err := c.Order.Detail(t.Context(), "sample/+&", &order.DetailParams{ShopOrderID: longID})
	if err != nil || detail.ShopOrderDetail == nil || detail.ShopOrderDetail.OrderID != longID {
		t.Fatal("invalid detail", err)
	}
	path = "/afterSale/Detail"
	body = `{"after_sale_id":"test","need_operation_record":false}`
	data = `{"order_info":{"shop_order_id":"987654321098765432109876"}}`
	sale, err := c.AfterSale.Detail(t.Context(), "sample/+&", &aftersale.DetailParams{AfterSaleID: "test", NeedOperationRecord: doudian.Ptr(false)})
	if err != nil || sale.OrderInfo == nil || sale.OrderInfo.ShopOrderID != longID {
		t.Fatal("invalid after-sale", err)
	}
	path = "/product/listV2"
	body = `{"page":1,"size":10,"status":0}`
	data = `{"page":1,"total":0}`
	_, err = c.Product.ListV2(t.Context(), "sample/+&", &product.ListV2Params{Page: 1, Size: 10, Status: doudian.Ptr(int64(0))})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAuth(t *testing.T) {
	var path, body, data string
	c := fixture(func(r *http.Request) (*http.Response, error) {
		payload, err := io.ReadAll(r.Body)
		if err != nil || r.URL.Path != path || r.URL.Query().Has("access_token") || string(payload) != body {
			t.Fatal("invalid grant request")
		}
		return reply(`{"code":10000,"data":` + data + `}`), nil
	})
	path = "/token/create"
	body = `{"code":"","grant_type":"authorization_self","shop_id":"12"}`
	data = `{"shop_id":12,"access_token":"fixture","expires_in":7200}`
	token, err := c.Auth.CreateTokenByShopID(t.Context(), "12")
	if err != nil || token.ShopID != "12" || token.ExpiresIn != 7200 {
		t.Fatal("invalid shop token", err)
	}
	data = `{"shop_id":13,"access_token":"fixture","expires_in":7200}`
	if _, err = c.Auth.CreateTokenByShopID(t.Context(), "12"); err == nil {
		t.Fatal("accepted another shop")
	}
	body = `{"code":"abc/茶<&>","grant_type":"authorization_code"}`
	if _, err = c.Auth.CreateTokenByCode(t.Context(), "abc/茶<&>"); err != nil {
		t.Fatal(err)
	}
	path = "/token/refresh"
	body = `{"grant_type":"refresh_token","refresh_token":"old"}`
	refreshed, err := c.Auth.RefreshToken(t.Context(), "old")
	if err != nil || refreshed.RefreshToken != "old" {
		t.Fatal("missing fallback", err)
	}
	data = `{"access_token":"fixture","expires_in":3600,"refresh_token":"next"}`
	refreshed, err = c.Auth.RefreshToken(t.Context(), "old")
	if err != nil || refreshed.RefreshToken != "next" {
		t.Fatal("missing rotation", err)
	}
	data = `{}`
	if _, err = c.Auth.RefreshToken(t.Context(), "old"); err == nil {
		t.Fatal("accepted incomplete token")
	}
}

func TestResponseErrors(t *testing.T) {
	for _, raw := range []string{`{`, `{}`, `{"code":10000,"data":null}`, `{"code":10000,"data":{"shop_order_detail":{"order_id":1.2}}}`} {
		c := fixture(func(*http.Request) (*http.Response, error) { return reply(raw), nil })
		result, err := c.Order.Detail(t.Context(), "fixture", &order.DetailParams{ShopOrderID: "12"})
		var decode *doudian.DecodeError
		if result != nil || !errors.As(err, &decode) {
			t.Fatal("expected decode error", err)
		}
	}
	c := fixture(func(*http.Request) (*http.Response, error) {
		return reply(`{"code":40004,"sub_code":"isv.20013","msg":"private","log_id":23}`), nil
	})
	_, err := c.Order.SearchList(t.Context(), "fixture", &order.SearchListParams{})
	var apiErr *doudian.APIError
	if !errors.As(err, &apiErr) || apiErr.SubCode != "isv.20013" || apiErr.LogID != "23" || apiErr.Code != 40004 || strings.Contains(err.Error(), "private") {
		t.Fatal("invalid API error")
	}
}

func TestTransport(t *testing.T) {
	calls := 0
	supplied := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1:
			res := reply("")
			res.StatusCode = 307
			res.Header = http.Header{"Location": {"https://example.invalid"}}
			return res, nil
		case 2:
			return nil, errors.New(r.URL.String())
		default:
			<-r.Context().Done()
			return nil, r.Context().Err()
		}
	})}
	c := doudian.NewClient("sample", "sample", doudian.WithTimeout(100*time.Millisecond), doudian.WithHTTPClient(supplied))
	if supplied.Timeout != 0 || supplied.CheckRedirect != nil {
		t.Fatal("modified caller's HTTP client")
	}
	params := &order.DetailParams{ShopOrderID: "42"}
	_, err := c.Order.Detail(t.Context(), "sample", params)
	var status *doudian.HTTPError
	if !errors.As(err, &status) || status.StatusCode != 307 || calls != 1 {
		t.Fatal("redirect followed", err)
	}
	_, err = c.Order.Detail(t.Context(), "private", params)
	var transport *doudian.TransportError
	if !errors.As(err, &transport) || strings.Contains(err.Error(), "private") || errors.Unwrap(err) != nil {
		t.Fatal("unredacted transport error")
	}
	_, err = c.Order.Detail(t.Context(), "sample", params)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("client timeout", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = c.Order.Detail(ctx, "sample", params); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var validation *doudian.ValidationError
	if _, err = c.Order.Detail(t.Context(), "", params); !errors.As(err, &validation) || calls != 3 {
		t.Fatal("unexpected transport call")
	}
}

func TestConcurrentApplicationsAndShops(t *testing.T) {
	transport := roundTrip(func(r *http.Request) (*http.Response, error) {
		var p order.DetailParams
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			return nil, err
		}
		q := r.URL.Query()
		if q.Get("access_token") != q.Get("app_key")+"-"+p.ShopOrderID {
			t.Error("credentials crossed calls")
		}
		return reply(`{"code":10000,"data":{}}`), nil
	})
	var wg sync.WaitGroup
	for _, app := range []string{"one", "two"} {
		c := doudian.NewClient(app, "sample", doudian.WithHTTPClient(&http.Client{Transport: transport}))
		for i := range 24 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				id := fmt.Sprint(i)
				if _, err := c.Order.Detail(t.Context(), app+"-"+id, &order.DetailParams{ShopOrderID: id}); err != nil {
					t.Error(err)
				}
			}()
		}
	}
	wg.Wait()
}
