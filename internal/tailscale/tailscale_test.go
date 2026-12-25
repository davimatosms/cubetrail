package tailscale

import "testing"

func TestParseHost(t *testing.T) {
	host, err := parseHost([]byte(`{"BackendState":"Running","Self":{"DNSName":"mac.tail1.ts.net."}}`))
	if err != nil || host != "mac.tail1.ts.net:8443" {
		t.Fatalf("host=%q err=%v", host, err)
	}
	for _, output := range []string{`{"BackendState":"Stopped","Self":{"DNSName":"mac.tail1.ts.net."}}`, `{"BackendState":"Running"}`, `x`} {
		if host, err := parseHost([]byte(output)); err == nil {
			t.Errorf("%s: host=%q", output, host)
		}
	}
}
