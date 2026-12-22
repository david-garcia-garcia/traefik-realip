package traefik_realip

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// Documentation ranges standing in for two CDNs. cloudflareClient is a visitor whose address belongs to the second one.
const (
	akamaiPeer       = "198.51.100.10:443"
	cloudflarePeer   = "192.0.2.10:443"
	directPeer       = "203.0.113.7:5555"
	cloudflareClient = "192.0.2.50"
)

func mixedConfig() *Config {
	cfg := CreateConfig()
	cfg.TrustAll = false
	cfg.RewriteRemoteAddr = true
	cfg.TrustedHeader = "X-Is-Trusted"
	cfg.Sources = []SourceConfig{
		{Name: "akamai", TrustedIPs: []string{"# from a ConfigMap\n198.51.100.0/24\n2001:db8:ed9e::/48\n"}, ProcessHeaders: []HeaderConfig{{HeaderName: "True-Client-IP"}}},
		{Name: "cloudflare", TrustedIPs: []string{"192.0.2.0/24"}, ProcessHeaders: []HeaderConfig{{HeaderName: "CF-Connecting-IP"}}},
	}
	return cfg
}

func TestSources(t *testing.T) {
	headers := func(trueClientIP, cfConnectingIP string) http.Header {
		h := http.Header{"X-Forwarded-For": {"1.1.1.1"}, "X-Real-Ip": {"1.1.1.1"}}
		if trueClientIP != "" {
			h.Set("True-Client-IP", trueClientIP)
		}
		if cfConnectingIP != "" {
			h.Set("CF-Connecting-IP", cfConnectingIP)
		}
		return h
	}
	xffConfig := mixedConfig()
	xffConfig.Sources[0].ProcessHeaders = []HeaderConfig{{HeaderName: "X-Forwarded-For", Strategy: StrategyRightmostUntrusted}}
	fallbackConfig := mixedConfig()
	fallbackConfig.Sources[0].ProcessHeaders = append(fallbackConfig.Sources[0].ProcessHeaders, xffConfig.Sources[0].ProcessHeaders...)
	overlapConfig := mixedConfig()
	overlapConfig.Sources[1].TrustedIPs = []string{"0.0.0.0/0"}

	tests := []struct {
		name       string
		cfg        *Config
		peer       string
		headers    http.Header
		realIP     string
		remoteAddr string
	}{
		{"first source ignores the header of the second", mixedConfig(), akamaiPeer, headers("203.0.113.7", "1.1.1.1"), "203.0.113.7", "203.0.113.7:0"},
		{"second source ignores the header of the first", mixedConfig(), cloudflarePeer, headers("1.1.1.1", "203.0.113.7"), "203.0.113.7", "203.0.113.7:0"},
		{"IPv6 source and visitor", mixedConfig(), "[2001:db8:ed9e::1]:443", headers("2001:db8:c::7", ""), "2001:db8:c::7", "[2001:db8:c::7]:0"},
		{"visitor with an address of the other source", mixedConfig(), akamaiPeer, headers(cloudflareClient, "1.1.1.1"), cloudflareClient, cloudflareClient + ":0"},
		{"direct traffic ignores every header", mixedConfig(), directPeer, headers("1.1.1.1", "1.1.1.1"), "203.0.113.7", directPeer},
		{"source without its header", mixedConfig(), akamaiPeer, headers("", "1.1.1.1"), "198.51.100.10", akamaiPeer},
		{"header that is not an address", mixedConfig(), akamaiPeer, headers("garbage", ""), "198.51.100.10", akamaiPeer},
		{"X-Forwarded-For skips only its own source", xffConfig, akamaiPeer, http.Header{"X-Forwarded-For": {"1.1.1.1, " + cloudflareClient + ", 198.51.100.20"}}, cloudflareClient, cloudflareClient + ":0"},
		{"repeated header uses the last line", mixedConfig(), akamaiPeer, http.Header{"True-Client-Ip": {"1.1.1.1", "203.0.113.7"}}, "203.0.113.7", "203.0.113.7:0"},
		{"invalid header moves on to the next one", fallbackConfig, akamaiPeer, http.Header{"True-Client-Ip": {"unknown"}, "X-Forwarded-For": {"1.1.1.1, 203.0.113.7"}}, "203.0.113.7", "203.0.113.7:0"},
		{"the first source wins when ranges overlap", overlapConfig, akamaiPeer, headers("203.0.113.7", "1.1.1.1"), "203.0.113.7", "203.0.113.7:0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			realIP, remoteAddr := resolve(t, tt.cfg, tt.peer, tt.headers)
			if realIP != tt.realIP {
				t.Errorf("X-Real-IP = %q, want %q", realIP, tt.realIP)
			}
			if remoteAddr != tt.remoteAddr {
				t.Errorf("RemoteAddr = %q, want %q", remoteAddr, tt.remoteAddr)
			}
		})
	}
}

func TestSourcesTrustedHeader(t *testing.T) {
	for peer, want := range map[string]string{akamaiPeer: "yes", cloudflarePeer: "yes", directPeer: "no"} {
		var got string
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.Header.Get("X-Is-Trusted") })
		handler, err := New(context.Background(), next, mixedConfig(), pluginName)
		if err != nil {
			t.Fatal(err)
		}
		req, _ := http.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = peer
		handler.ServeHTTP(nil, req)
		if got != want {
			t.Errorf("peer %s: X-Is-Trusted = %q, want %q", peer, got, want)
		}
	}
}

func TestSourcesValidation(t *testing.T) {
	tests := map[string]struct {
		change func(*Config)
		want   string
	}{
		"trustAll":               {func(c *Config) { c.TrustAll = true }, "sources requires trustAll: false"},
		"leftover trustedIPs":    {func(c *Config) { c.TrustedIPs = []string{"10.0.0.0/8"} }, "trustedIPs cannot be combined"},
		"leftover headers":       {func(c *Config) { c.ProcessHeaders = c.ProcessHeaders[:1] }, "processHeaders cannot be combined"},
		"source without ranges":  {func(c *Config) { c.Sources[1].TrustedIPs = []string{"# empty\n"} }, `sources[1] "cloudflare": trustedIPs`},
		"source, invalid range":  {func(c *Config) { c.Sources[0].TrustedIPs = []string{"198.51.100.0/99"} }, `sources[0] "akamai"`},
		"source, no headers":     {func(c *Config) { c.Sources[0].ProcessHeaders = nil }, `sources[0] "akamai": processHeaders`},
		"source, unnamed header": {func(c *Config) { c.Sources[0].ProcessHeaders = []HeaderConfig{{}} }, `sources[0] "akamai": headerName`},
		"source, bad strategy":   {func(c *Config) { c.Sources[0].ProcessHeaders[0].Strategy = "rightmost" }, `sources[0] "akamai": invalid strategy`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := mixedConfig()
			tt.change(cfg)
			_, err := New(context.Background(), &noopHandler{}, cfg, pluginName)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}
