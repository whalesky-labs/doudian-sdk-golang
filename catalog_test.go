package doudian_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// Exercise the public method and transport of every documented operation, including
// the APIs returning bare lists, numbers, maps and booleans. No live requests.
func TestCatalog(t *testing.T) {
	index, err := os.ReadFile("docs/api.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile(`(?m)^\| (/[^ ]+) \| \[(\w+)\.(\w+)\]`).FindAllStringSubmatch(string(index), -1)
	seen := map[string]bool{}
	for _, row := range rows {
		path, group, method := row[1], row[2], row[3]
		if seen[path] {
			t.Fatalf("duplicate path %s", path)
		}
		seen[path] = true
		t.Run(group+"."+method, func(t *testing.T) {
			var data []byte
			calls := 0
			c := fixture(func(r *http.Request) (*http.Response, error) {
				calls++
				raw, err := io.ReadAll(r.Body)
				q := r.URL.Query()
				if err != nil || !json.Valid(raw) || r.URL.Path != path || q.Get("method") != strings.ReplaceAll(path[1:], "/", ".") || q.Has("access_token") != (group != "Auth") {
					t.Fatalf("invalid route for %s", path)
				}
				return reply(`{"code":10000,"data":` + string(data) + `}`), nil
			})
			service := reflect.ValueOf(c).Elem().FieldByName(group)
			if !service.IsValid() || service.IsNil() {
				t.Fatal("missing service")
			}
			fn := service.MethodByName(method)
			if !fn.IsValid() {
				t.Fatal("missing operation")
			}
			sig := fn.Type()
			args := []reflect.Value{reflect.ValueOf(t.Context())}
			if group != "Auth" {
				args = append(args, reflect.ValueOf("fixture"))
			}
			args = append(args, reflect.New(sig.In(sig.NumIn()-1).Elem()))
			typ := sig.Out(0).Elem()
			switch typ.Kind() {
			case reflect.Slice:
				data = []byte("[]")
			case reflect.Bool:
				data = []byte("false")
			case reflect.Int64:
				data = []byte("0")
			default:
				data = []byte("{}")
			}
			result := fn.Call(args)
			if calls != 1 || !result[1].IsNil() || result[0].IsNil() {
				t.Fatal("unexpected response", result[1].Interface())
			}
		})
	}
	if len(seen) != 316 {
		t.Fatalf("expected 316 API operations, got %d", len(seen))
	}
}

func TestSPICatalog(t *testing.T) {
	service := reflect.ValueOf(fixture(nil).SPI)
	if service.NumMethod() != 6 {
		t.Fatalf("expected six SPI operations, got %d", service.NumMethod())
	}
	const path = "/spi?app_key=sample-app&timestamp=1700000000&sign_method=hmac-sha256&sign="
	const signed = "6f5bedece7f48b8585a62ef4bee6bfd8e35d77ceb7f386580276b8bfd2048dd9"
	const body = `{"trade_order_no":"x&y","outer_order_id":"42"}`
	for i := range service.NumMethod() {
		t.Run(service.Type().Method(i).Name, func(t *testing.T) {
			fn := service.Method(i)
			for _, sig := range []string{signed, "invalid"} {
				r := httptest.NewRequest(http.MethodPost, path+sig, strings.NewReader(body))
				result := fn.Call([]reflect.Value{reflect.ValueOf(r)})
				valid := sig == signed
				if result[0].IsNil() == valid || result[1].IsNil() != valid {
					t.Fatalf("unexpected result for valid=%t", valid)
				}
			}
		})
	}
}
