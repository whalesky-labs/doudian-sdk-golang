package signature

import "testing"

func TestWireCompatibility(t *testing.T) {
	// Fixed test vectors from SignUtil in the PHP SDK, version 2.1.4.
	for _, tc := range []struct{ method, raw, want string }{
		{"order.searchList", `{"size":50,"page":0,"create_time_start":1700000000,"create_time_end":1700000003}`, "a26c1b26056dea1da75f9c92c212feed6be5a7ddcc1e36cfb43596773604f711"},
		{"token.refresh", `{"grant_type":"refresh_token","refresh_token":"sample/&<>"}`, "3e5f42d40f958491e79fe3a621689bd6db1a8a1f270cc9695418e370c3715f59"},
	} {
		body, err := Object([]byte(tc.raw), false)
		if err != nil || API("sample-app", "sample-signing-key", tc.method, "1700000000", body) != tc.want {
			t.Errorf("signature mismatch for %s", tc.method)
		}
	}
	raw := []byte(`{"z":[{"y":123456789012345678901234,"a":"茶/&"}],"a":false}`)
	sorted, err := Object(raw, false)
	if err != nil || string(sorted) != `{"a":false,"z":[{"a":"茶/&","y":123456789012345678901234}]}` {
		t.Fatal("unexpected canonical JSON")
	}
	for _, s := range []string{"null", "[]", "{}{}", "{} ?"} {
		if _, err := Object([]byte(s), false); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}
