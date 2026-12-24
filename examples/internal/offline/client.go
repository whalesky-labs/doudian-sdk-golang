// Package offline provides synthetic responses for the runnable examples.
package offline

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// HTTPClient routes all requests to a local fixture.
func HTTPClient() *http.Client { return &http.Client{Transport: transport{}} }

type transport struct{}

func (transport) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	var body string
	switch req.URL.Path {
	case "/token/create":
		body = `{"code":10000,"data":{"shop_id":42,"access_token":"fixture","refresh_token":"refresh-fixture","expires_in":7200}}`
	case "/token/refresh":
		body = `{"code":10000,"data":{"shop_id":42,"access_token":"next-fixture","refresh_token":"next-refresh-fixture","expires_in":7200}}`
	case "/order/orderDetail":
		body = `{"code":10000,"data":{"shop_order_detail":{"order_id":"00042","order_status":2}}}`
	case "/order/searchList":
		body = `{"code":10000,"data":{"total":2,"shop_order_list":[{"order_id":987654321098765432109876},{"order_id":"00042"}]}}`
	default:
		return nil, fmt.Errorf("unexpected API path %s", req.URL.Path)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}
