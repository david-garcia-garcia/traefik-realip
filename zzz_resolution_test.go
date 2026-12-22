package traefik_realip

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// Documentation ranges standing in for the CDN edge servers.
var edgeRanges = []string{"198.51.100.0/24", "2001:db8:ed9e::/48"}

func recommendedConfig() *Config {
	cfg := CreateConfig()
	cfg.TrustAll = false
	cfg.TrustedIPs = edgeRanges
	cfg.RewriteRemoteAddr = true
	cfg.ProcessHeaders = []HeaderConfig{
		{HeaderName: "True-Client-IP"},
		{HeaderName: "X-Forwarded-For", Strategy: StrategyRightmostUntrusted},
		{HeaderName: "clientAddress"},
	}
	return cfg
}

// resolve returns the X-Real-IP header and the RemoteAddr seen by the next handler.
func resolve(t *testing.T, cfg *Config, peer string, headers http.Header) (string, string) {
	t.Helper()
	var realIP, remoteAddr string
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		realIP, remoteAddr = r.Header.Get("X-Real-IP"), r.RemoteAddr
	})
	handler, err := New(context.Background(), next, cfg, pluginName)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = peer
	for name, values := range headers {
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}
	handler.ServeHTTP(httptest.NewRecorder(), req)
	return realIP, remoteAddr
}

func TestResolution(t *testing.T) {
	const edge = "198.51.100.10:443"
	xff := func(lines ...string) http.Header { return http.Header{"X-Forwarded-For": lines} }

	tests := []struct {
		name       string
		peer       string
		headers    http.Header
		realIP     string
		remoteAddr string
	}{
		{"single hop", edge, xff("203.0.113.7"), "203.0.113.7", "203.0.113.7:0"},
		{"forged left side is ignored", edge, xff("1.1.1.1, 203.0.113.7"), "203.0.113.7", "203.0.113.7:0"},
		{"edge hops are skipped", edge, xff("1.1.1.1, 203.0.113.7, 198.51.100.20, 198.51.100.21"), "203.0.113.7", "203.0.113.7:0"},
		{"forged trusted IP on the left", edge, xff("198.51.100.99, 203.0.113.7, 198.51.100.20"), "203.0.113.7", "203.0.113.7:0"},
		{"repeated hops", edge, xff("203.0.113.7, 1.1.1.1, 203.0.113.7"), "203.0.113.7", "203.0.113.7:0"},
		{"several field lines", edge, xff("1.1.1.1", "203.0.113.7, 198.51.100.20"), "203.0.113.7", "203.0.113.7:0"},
		{"ports and empty hops", edge, xff("1.1.1.1, 203.0.113.7:5555, , "), "203.0.113.7", "203.0.113.7:0"},
		{"IPv6 client and edge", "[2001:db8:ed9e::1]:443", xff("1.1.1.1, 2001:db8:c::7, 2001:db8:ed9e::2"), "2001:db8:c::7", "[2001:db8:c::7]:0"},
		{"IPv4-mapped client", edge, xff("::ffff:203.0.113.7"), "203.0.113.7", "203.0.113.7:0"},
		{"every hop trusted gives the origin", edge, xff("198.51.100.30, 198.51.100.20"), "198.51.100.30", "198.51.100.30:0"},
		{"invalid hop never exposes what is on its left", edge, xff("1.1.1.1, garbage, 198.51.100.20"), "198.51.100.10", edge},
		{"no header", edge, nil, "198.51.100.10", edge},
		{"True-Client-IP wins", edge, http.Header{"True-Client-Ip": {"203.0.113.9"}, "X-Forwarded-For": {"203.0.113.7"}}, "203.0.113.9", "203.0.113.9:0"},
		{"untrusted peer cannot use headers", "192.0.2.1:1234", http.Header{"True-Client-Ip": {"1.1.1.1"}, "X-Forwarded-For": {"1.1.1.1"}, "X-Real-Ip": {"1.1.1.1"}}, "192.0.2.1", "192.0.2.1:1234"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			realIP, remoteAddr := resolve(t, recommendedConfig(), tt.peer, tt.headers)
			if realIP != tt.realIP {
				t.Errorf("X-Real-IP = %q, want %q", realIP, tt.realIP)
			}
			if remoteAddr != tt.remoteAddr {
				t.Errorf("RemoteAddr = %q, want %q", remoteAddr, tt.remoteAddr)
			}
		})
	}
}

func TestRewriteRemoteAddr(t *testing.T) {
	const edge = "198.51.100.10:443"

	t.Run("off by default", func(t *testing.T) {
		cfg := recommendedConfig()
		cfg.RewriteRemoteAddr = CreateConfig().RewriteRemoteAddr
		if _, got := resolve(t, cfg, edge, http.Header{"X-Forwarded-For": {"203.0.113.7"}}); got != edge {
			t.Errorf("RemoteAddr = %q, want it untouched", got)
		}
	})

	t.Run("a value that is not an IP is not written", func(t *testing.T) {
		if _, got := resolve(t, recommendedConfig(), edge, http.Header{"True-Client-Ip": {"garbage"}}); got != edge {
			t.Errorf("RemoteAddr = %q, want it untouched", got)
		}
	})
}

func TestResolutionValidation(t *testing.T) {
	tests := map[string]func(*Config){
		"unknown strategy":                 func(c *Config) { c.ProcessHeaders[1].Strategy = "rightmost" },
		"RightmostUntrusted with trustAll": func(c *Config) { c.TrustAll, c.RewriteRemoteAddr = true, false },
		"rewriteRemoteAddr with trustAll":  func(c *Config) { c.TrustAll, c.ProcessHeaders[1].Strategy = true, "" },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := recommendedConfig()
			change(cfg)
			if _, err := New(context.Background(), &noopHandler{}, cfg, pluginName); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestIsTrustedIP(t *testing.T) {
	cfg := recommendedConfig()
	cfg.TrustedIPs = []string{
		"2a02:26f0::/32", "38.0.0.0/8", "::ffff:10.0.0.0/104",
		"192.168.0.0/16", "192.168.1.0/24", "203.0.113.7/32", "::1/128",
	}
	handler, err := New(context.Background(), http.NotFoundHandler(), cfg, pluginName)
	if err != nil {
		t.Fatal(err)
	}
	plugin := handler.(*Plugin)

	for ip, want := range map[string]bool{
		"2a02:26f0::1":    true,
		"2a02:26f1::1":    false,
		"42.2.38.240":     false, // the first 32 bits of 2a02:26f0::
		"38.1.2.3":        true,
		"2600:1400::1":    false, // 0x26 = 38
		"10.1.2.3":        true,  // IPv4-mapped CIDR
		"::ffff:10.1.2.3": true,
		"11.1.2.3":        false,
		"192.168.1.255":   true, // both nested ranges
		"192.168.2.1":     true, // only the wider range
		"192.169.0.0":     false,
		"203.0.113.7":     true,
		"203.0.113.8":     false,
		"::1":             true,
		"::2":             false,
	} {
		if got := plugin.isTrustedIP(net.ParseIP(ip)); got != want {
			t.Errorf("isTrustedIP(%s) = %v, want %v", ip, got, want)
		}
	}
	if plugin.isTrustedIP(nil) {
		t.Error("isTrustedIP(nil) = true, want false")
	}
}

func TestInvalidTrustedIPs(t *testing.T) {
	for _, entry := range []string{"invalid-cidr", "192.168.1.0/33", "2001:db8::/129", "192.168.1", "10.0.0.1"} {
		cfg := recommendedConfig()
		cfg.TrustedIPs = []string{entry}
		if _, err := New(context.Background(), http.NotFoundHandler(), cfg, pluginName); err == nil {
			t.Errorf("New accepted trustedIPs entry %q", entry)
		}
	}
}

func TestParseTrustedIPs(t *testing.T) {
	// Traefik turns a string into a list by splitting it on commas.
	fromString := func(s string) []string { return strings.Split(s, ",") }

	tests := []struct {
		name    string
		entries []string
		want    []string
		wantErr bool
	}{
		{"list", []string{"10.0.0.0/8", "2001:db8::/32"}, []string{"10.0.0.0/8", "2001:db8::/32"}, false},
		{"one per line, CRLF and trailing newline", fromString("10.0.0.0/8\r\n2001:db8::/32\r\n"), []string{"10.0.0.0/8", "2001:db8::/32"}, false},
		{"commas and spaces", fromString("10.0.0.0/8, 11.0.0.0/8 ,\n 12.0.0.0/8"), []string{"10.0.0.0/8", "11.0.0.0/8", "12.0.0.0/8"}, false},
		{"comments", fromString("# CDN, IPv4 and IPv6\n10.0.0.0/8 # a, b\n\n#11.0.0.0/8\n12.0.0.0/8"), []string{"10.0.0.0/8", "12.0.0.0/8"}, false},
		{"several blocks", []string{"10.0.0.0/8\n11.0.0.0/8", "12.0.0.0/8"}, []string{"10.0.0.0/8", "11.0.0.0/8", "12.0.0.0/8"}, false},
		{"CIDR after a comma in a comment", fromString("# old, 11.0.0.0/8\n10.0.0.0/8"), nil, true},
		{"commented entry does not swallow the next", []string{"10.0.0.0/8 # lan", "11.0.0.0/8"}, nil, true},
		{"only comments", fromString("# nothing\n"), nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseTrustedIPs(tt.entries)
			if (err != nil) != tt.wantErr || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, %v; want %q, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestTrustedIPsBlockIsValidated(t *testing.T) {
	for name, block := range map[string]string{"only comments": "# nothing\n", "invalid CIDR": "10.0.0.0/8\nnope"} {
		cfg := recommendedConfig()
		cfg.TrustedIPs = []string{block}
		if _, err := New(context.Background(), &noopHandler{}, cfg, pluginName); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
