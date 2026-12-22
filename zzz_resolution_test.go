package traefik_realip

import (
	"net"
	"net/http"
	"strings"
	"testing"
)

type resolutionCase struct {
	name        string
	cfg         *Config
	peer        string
	headers     http.Header
	clientIP    string
	remoteAddr  string
	diagnostics string // without the peer
}

func runResolutionCases(t *testing.T, tests []resolutionCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			received, _, _ := serve(t, tt.cfg, tt.peer, tt.headers)
			if received == nil {
				t.Fatal("the next handler was not called")
			}
			if got := received.Header.Values("X-Real-IP"); len(got) != 1 || got[0] != tt.clientIP {
				t.Errorf("X-Real-IP = %q, want %q", got, tt.clientIP)
			}
			if received.RemoteAddr != tt.remoteAddr {
				t.Errorf("RemoteAddr = %q, want %q", received.RemoteAddr, tt.remoteAddr)
			}
			peer, _, _ := net.SplitHostPort(tt.peer)
			peer, _, _ = strings.Cut(peer, "%")
			want := tt.diagnostics + ", peer=" + peer
			if got := received.Header.Values("X-Real-IP-Diagnostics"); len(got) != 1 || got[0] != want {
				t.Errorf("X-Real-IP-Diagnostics = %q, want %q", got, want)
			}
		})
	}
}

func TestSources(t *testing.T) {
	headers := func(trueClientIP, cfConnectingIP string) http.Header {
		h := http.Header{"X-Forwarded-For": {"1.1.1.1"}, "X-Real-Ip": {"1.1.1.1"}, "X-Real-Ip-Diagnostics": {"source=forged"}}
		if trueClientIP != "" {
			h.Set("True-Client-IP", trueClientIP)
		}
		if cfConnectingIP != "" {
			h.Set("CF-Connecting-IP", cfConnectingIP)
		}
		return h
	}
	fallback := testConfig()
	fallback.Sources[0].Headers = []string{"True-Client-IP", "X-Forwarded-For"}
	spaces := testConfig() // what "True-Client-IP, X-Forwarded-For" becomes
	spaces.Sources[0].Headers = []string{"True-Client-IP", " X-Forwarded-For"}
	linkLocal := testConfig()
	linkLocal.Sources[0].TrustedIPs = []string{"fe80::/10"}
	overlap := testConfig() // the wide range is first
	overlap.Sources[0], overlap.Sources[1] = overlap.Sources[1], overlap.Sources[0]
	overlap.Sources[0].TrustedIPs = []string{"0.0.0.0/0", "::/0"}
	noHeaders := testConfig()
	noHeaders.AllowDirect, noHeaders.Sources[0].Headers = false, nil

	const (
		akamai   = "source=akamai, ip=True-Client-IP"
		noHeader = "source=akamai, ip=connection, reason=no-valid-header"
		direct   = "source=direct, ip=connection"
	)
	runResolutionCases(t, []resolutionCase{
		{"first source ignores the header of the second", testConfig(), akamaiPeer, headers("203.0.113.7", "1.1.1.1"), "203.0.113.7", "203.0.113.7:0", akamai},
		{"second source ignores the header of the first", testConfig(), cloudflarePeer, headers("1.1.1.1", "203.0.113.7"), "203.0.113.7", "203.0.113.7:0", "source=cloudflare, ip=CF-Connecting-IP"},
		{"IPv6 source and visitor", testConfig(), "[2001:db8:ed9e::1]:443", headers("2001:db8:c::7", ""), "2001:db8:c::7", "[2001:db8:c::7]:0", akamai},
		{"visitor with an address of the other source", testConfig(), akamaiPeer, headers(cloudflareClient, "1.1.1.1"), cloudflareClient, cloudflareClient + ":0", akamai},
		{"visitor with an address of its own source", testConfig(), akamaiPeer, headers("198.51.100.77", ""), "198.51.100.77", "198.51.100.77:0", akamai},
		{"visitor that is the peer keeps its port", testConfig(), akamaiPeer, headers("198.51.100.10", ""), "198.51.100.10", akamaiPeer, akamai},
		{"direct traffic ignores every header", testConfig(), directPeer, headers("1.1.1.1", "1.1.1.1"), "203.0.113.7", directPeer, direct},
		{"direct IPv6 traffic", testConfig(), "[2001:db8:c::7]:5555", headers("1.1.1.1", "1.1.1.1"), "2001:db8:c::7", "[2001:db8:c::7]:5555", direct},
		{"source without its header", testConfig(), akamaiPeer, headers("", "1.1.1.1"), "198.51.100.10", akamaiPeer, noHeader},
		{"header that is not an address", testConfig(), akamaiPeer, headers("garbage, action=rejected", ""), "198.51.100.10", akamaiPeer, noHeader},
		{"repeated header uses the last line", testConfig(), akamaiPeer, http.Header{"True-Client-Ip": {"1.1.1.1", "203.0.113.7"}}, "203.0.113.7", "203.0.113.7:0", akamai},
		{"headers are read in order", fallback, akamaiPeer, headers("203.0.113.7", ""), "203.0.113.7", "203.0.113.7:0", akamai},
		{"invalid header moves on to the next one", fallback, akamaiPeer, http.Header{"True-Client-Ip": {"unknown"}, "X-Forwarded-For": {"1.1.1.1, 203.0.113.7"}}, "203.0.113.7", "203.0.113.7:0", "source=akamai, ip=X-Forwarded-For"},
		{"spaces around a header name", spaces, akamaiPeer, http.Header{"X-Forwarded-For": {"203.0.113.7"}}, "203.0.113.7", "203.0.113.7:0", "source=akamai, ip=X-Forwarded-For"},
		{"link-local proxy with a zone", linkLocal, "[fe80::1%eth0]:443", headers("203.0.113.7", ""), "203.0.113.7", "203.0.113.7:0", akamai},
		{"link-local peer without its header", linkLocal, "[fe80::1%eth0]:443", nil, "fe80::1", "[fe80::1%eth0]:443", noHeader},
		{"the most specific range wins", overlap, akamaiPeer, headers("203.0.113.7", "1.1.1.1"), "203.0.113.7", "203.0.113.7:0", akamai},
		{"source without headers", noHeaders, akamaiPeer, headers("1.1.1.1", "1.1.1.1"), "198.51.100.10", akamaiPeer, "source=akamai, ip=connection"},
	})
}

func TestForwardedFor(t *testing.T) {
	cfg := testConfig()
	cfg.Sources[0].Headers = []string{"X-Forwarded-For"}
	xff := func(lines ...string) http.Header { return http.Header{"X-Forwarded-For": lines} }
	const found = "source=akamai, ip=X-Forwarded-For"
	const notFound = "source=akamai, ip=connection, reason=no-valid-header"

	runResolutionCases(t, []resolutionCase{
		{"single hop", cfg, akamaiPeer, xff("203.0.113.7"), "203.0.113.7", "203.0.113.7:0", found},
		{"forged left side is ignored", cfg, akamaiPeer, xff("1.1.1.1, 203.0.113.7"), "203.0.113.7", "203.0.113.7:0", found},
		{"proxies are skipped", cfg, akamaiPeer, xff("1.1.1.1, 203.0.113.7, 198.51.100.20, 198.51.100.21"), "203.0.113.7", "203.0.113.7:0", found},
		{"only its own proxies are skipped", cfg, akamaiPeer, xff("1.1.1.1, " + cloudflareClient + ", 198.51.100.20"), cloudflareClient, cloudflareClient + ":0", found},
		{"forged proxy on the left", cfg, akamaiPeer, xff("198.51.100.99, 203.0.113.7, 198.51.100.20"), "203.0.113.7", "203.0.113.7:0", found},
		{"repeated hops", cfg, akamaiPeer, xff("203.0.113.7, 1.1.1.1, 203.0.113.7"), "203.0.113.7", "203.0.113.7:0", found},
		{"several field lines", cfg, akamaiPeer, xff("1.1.1.1", "203.0.113.7, 198.51.100.20"), "203.0.113.7", "203.0.113.7:0", found},
		{"ports and empty hops", cfg, akamaiPeer, xff("1.1.1.1, 203.0.113.7:5555, , "), "203.0.113.7", "203.0.113.7:0", found},
		{"IPv6", cfg, "[2001:db8:ed9e::1]:443", xff("1.1.1.1, [2001:db8:c::7]:5555, 2001:db8:ed9e::2"), "2001:db8:c::7", "[2001:db8:c::7]:0", found},
		{"IPv4-mapped client", cfg, akamaiPeer, xff("::ffff:203.0.113.7"), "203.0.113.7", "203.0.113.7:0", found},
		{"every hop trusted gives the origin", cfg, akamaiPeer, xff("198.51.100.30, 198.51.100.20"), "198.51.100.30", "198.51.100.30:0", found},
		{"invalid hop never exposes what is on its left", cfg, akamaiPeer, xff("1.1.1.1, garbage, 198.51.100.20"), "198.51.100.10", akamaiPeer, notFound},
		{"a port without an address is an invalid hop", cfg, akamaiPeer, xff("1.1.1.1, :5555, 198.51.100.20"), "198.51.100.10", akamaiPeer, notFound},
		{"no header", cfg, akamaiPeer, nil, "198.51.100.10", akamaiPeer, notFound},
	})
}

func TestSpecialHeaders(t *testing.T) {
	withHeaders := func(names ...string) *Config {
		cfg := testConfig()
		cfg.Sources[0].Headers = names
		return cfg
	}
	realIP := withHeaders("X-Real-IP", "X-Forwarded-For")
	cloudFront := withHeaders("CloudFront-Viewer-Address")
	const (
		fromXFF  = "source=akamai, ip=X-Forwarded-For"
		fromCF   = "source=akamai, ip=CloudFront-Viewer-Address"
		notFound = "source=akamai, ip=connection, reason=no-valid-header"
	)
	viewer := func(value string) http.Header { return http.Header{"Cloudfront-Viewer-Address": {value}} }

	runResolutionCases(t, []resolutionCase{
		{"X-Real-IP from the proxy", realIP, akamaiPeer, http.Header{"X-Real-Ip": {"203.0.113.7"}, "X-Forwarded-For": {"1.1.1.1"}}, "203.0.113.7", "203.0.113.7:0", "source=akamai, ip=X-Real-IP"},
		{"X-Real-IP filled by Traefik", realIP, akamaiPeer, http.Header{"X-Real-Ip": {"198.51.100.10"}, "X-Forwarded-For": {"203.0.113.7"}}, "203.0.113.7", "203.0.113.7:0", fromXFF},
		{"only X-Real-IP, filled by Traefik", withHeaders("X-Real-IP"), akamaiPeer, http.Header{"X-Real-Ip": {"198.51.100.10"}}, "198.51.100.10", akamaiPeer, notFound},
		{"CloudFront IPv4", cloudFront, akamaiPeer, viewer("203.0.113.7:46532"), "203.0.113.7", "203.0.113.7:0", fromCF},
		{"CloudFront IPv6", cloudFront, akamaiPeer, viewer("2001:db8:c::7:4653"), "2001:db8:c::7", "[2001:db8:c::7]:0", fromCF},
		{"CloudFront IPv6 in brackets", cloudFront, akamaiPeer, viewer("[2001:db8:c::7]:4653"), "2001:db8:c::7", "[2001:db8:c::7]:0", fromCF},
		{"brackets without a port", testConfig(), akamaiPeer, http.Header{"True-Client-Ip": {"[2001:db8:c::7]"}}, "2001:db8:c::7", "[2001:db8:c::7]:0", "source=akamai, ip=True-Client-IP"},
	})
}

func TestRequireHeader(t *testing.T) {
	cfg := testConfig()
	cfg.RejectStatusCode = 470
	cfg.Sources[0].RequireHeader = true

	if received, _, rec := serve(t, cfg, akamaiPeer, http.Header{"True-Client-Ip": {"203.0.113.7"}}); received == nil || rec.Code != http.StatusOK {
		t.Errorf("status %d with a valid header, want the request to go through", rec.Code)
	}
	if received, _, rec := serve(t, cfg, cloudflarePeer, nil); received == nil || rec.Code != http.StatusOK {
		t.Errorf("status %d from a source that does not require it, want the request to go through", rec.Code)
	}
	received, logged, rec := serve(t, cfg, akamaiPeer, http.Header{"True-Client-Ip": {"garbage"}})
	if received != nil || rec.Code != 470 {
		t.Errorf("status %d without a valid header, want 470", rec.Code)
	}
	want := "source=akamai, ip=connection, reason=no-valid-header, action=rejected, peer=198.51.100.10"
	if got := logged.Header.Get("X-Real-IP-Diagnostics"); got != want {
		t.Errorf("X-Real-IP-Diagnostics = %q, want %q", got, want)
	}
}

func TestOutputOptions(t *testing.T) {
	cfg := testConfig()
	cfg.ClientIPHeader = "X-Client-IP"
	cfg.DiagnosticsHeader = ""
	cfg.RewriteRemoteAddr = CreateConfig().RewriteRemoteAddr

	received, _, _ := serve(t, cfg, akamaiPeer, http.Header{"True-Client-Ip": {"203.0.113.7"}, "X-Client-Ip": {"1.1.1.1"}})
	if got := received.Header.Get("X-Client-IP"); got != "203.0.113.7" {
		t.Errorf("X-Client-IP = %q, want the client", got)
	}
	if received.RemoteAddr != akamaiPeer {
		t.Errorf("RemoteAddr = %q, want it untouched by default", received.RemoteAddr)
	}
	if got := received.Header.Get("X-Real-IP"); got != "203.0.113.7" {
		t.Errorf("X-Real-IP = %q, want the client too", got)
	}
	for _, name := range []string{"X-Real-IP-Diagnostics", ""} {
		if values, ok := received.Header[http.CanonicalHeaderKey(name)]; ok {
			t.Errorf("header %q = %q, want none", name, values)
		}
	}
}

func TestRejectDirect(t *testing.T) {
	cfg := testConfig()
	cfg.AllowDirect = false

	t.Run("sources are accepted, even without a valid header", func(t *testing.T) {
		for _, headers := range []http.Header{{"True-Client-Ip": {"203.0.113.7"}}, nil} {
			if received, _, rec := serve(t, cfg, akamaiPeer, headers); received == nil || rec.Code != http.StatusOK {
				t.Errorf("headers %v: status %d, want the request to go through", headers, rec.Code)
			}
		}
	})

	for _, status := range []int{http.StatusForbidden, 470} {
		cfg.RejectStatusCode = status
		received, logged, rec := serve(t, cfg, directPeer, http.Header{"True-Client-Ip": {"1.1.1.1"}, "X-Real-Ip-Diagnostics": {"source=akamai"}})
		if received != nil {
			t.Error("the next handler was called")
		}
		if rec.Code != status {
			t.Errorf("status = %d, want %d", rec.Code, status)
		}
		if got := logged.Header.Get("X-Real-IP"); got != "203.0.113.7" {
			t.Errorf("X-Real-IP in the log = %q, want the address of the connection", got)
		}
		if got := logged.Header.Get("X-Real-IP-Diagnostics"); got != "source=direct, ip=connection, action=rejected, peer=203.0.113.7" {
			t.Errorf("X-Real-IP-Diagnostics in the log = %q", got)
		}
	}
}
