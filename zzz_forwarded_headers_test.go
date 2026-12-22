package traefik_realip

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func forgedHeaders() http.Header {
	forged := http.Header{"X-Forwarded-Server": {"traefik"}, "X-Forwarded-User": {"kept"}, "Accept": {"kept"}}
	for name := range forwardedHeaders {
		forged[name] = []string{"forged"}
	}
	for _, alias := range []string{"X_Forwarded_Proto", "X-Forwarded_Host", "X_Real_Ip", "X_Forwarded_Server"} {
		forged[alias] = []string{"forged"}
	}
	return forged
}

func TestResetForwardedHeaders(t *testing.T) {
	tests := []struct {
		name   string
		host   string
		tls    bool
		extra  http.Header
		scheme bool
		proto  string
		port   string
	}{
		{"http", "example.com", false, nil, true, "http", "80"},
		{"https", "example.com", true, nil, true, "https", "443"},
		{"port in the host", "example.com:8443", true, nil, false, "https", "8443"},
		{"IPv6 host", "[2001:db8::1]:8080", false, nil, false, "http", "8080"},
		{"websocket", "example.com", false, http.Header{"Connection": {"keep-alive, Upgrade"}, "Upgrade": {"websocket"}}, true, "ws", "80"},
		{"secure websocket", "example.com", true, http.Header{"Connection": {"upgrade"}, "Upgrade": {"WebSocket"}}, true, "wss", "443"},
		{"other upgrade", "example.com", false, http.Header{"Connection": {"upgrade"}, "Upgrade": {"h2c"}}, true, "http", "80"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Host, req.Header = tt.host, forgedHeaders()
			if tt.tls {
				req.TLS = &tls.ConnectionState{}
			}
			want := http.Header{
				"Accept": {"kept"}, "X-Forwarded-User": {"kept"}, "X-Forwarded-Server": {"traefik"}, "X-Real-Ip": {"203.0.113.7"},
				"X-Forwarded-Proto": {tt.proto}, "X-Forwarded-Port": {tt.port}, "X-Forwarded-Host": {tt.host},
			}
			for name, values := range tt.extra {
				req.Header[name], want[name] = values, values
			}
			if tt.scheme {
				want["X-Forwarded-Scheme"], want["X-Scheme"] = []string{tt.proto}, []string{tt.proto}
			} else {
				delete(req.Header, "X-Forwarded-Scheme")
				delete(req.Header, "X-Scheme")
			}

			resetForwardedHeaders(req, "203.0.113.7")
			if !reflect.DeepEqual(req.Header, want) {
				t.Errorf("headers = %v, want %v", req.Header, want)
			}
		})
	}
}

func TestForwardedHeadersBySource(t *testing.T) {
	cfg := testConfig()
	cfg.ClientIPHeader = "X-Client-IP"

	t.Run("direct traffic is reset", func(t *testing.T) {
		received, _, _ := serve(t, cfg, directPeer, http.Header{"X-Forwarded-Proto": {"https"}, "X-Forwarded-For": {"1.1.1.1"}, "X-Real-Ip": {"1.1.1.1"}})
		if got := received.Header.Get("X-Forwarded-Proto"); got != "http" {
			t.Errorf("X-Forwarded-Proto = %q, want http", got)
		}
		if got := received.Header.Values("X-Forwarded-For"); len(got) != 0 {
			t.Errorf("X-Forwarded-For = %q, want none", got)
		}
		if got := received.Header.Get("X-Real-Ip"); got != "203.0.113.7" {
			t.Errorf("X-Real-Ip = %q, want the address of the connection", got)
		}
	})

	t.Run("rejected traffic is reset for the access log", func(t *testing.T) {
		rejecting := testConfig()
		rejecting.AllowDirect = false
		_, logged, _ := serve(t, rejecting, directPeer, http.Header{"X-Forwarded-For": {"1.1.1.1"}})
		if got := logged.Header.Values("X-Forwarded-For"); len(got) != 0 {
			t.Errorf("X-Forwarded-For = %q, want none", got)
		}
	})

	t.Run("the headers of a source are kept", func(t *testing.T) {
		for _, trueClientIP := range []string{"203.0.113.7", "garbage"} {
			headers := http.Header{"True-Client-Ip": {trueClientIP}, "X-Forwarded-Proto": {"https"}, "X-Forwarded-For": {"203.0.113.7"}, "X-Forwarded-Host": {"example.com"}}
			received, _, _ := serve(t, cfg, akamaiPeer, headers)
			for name, values := range headers {
				if got := received.Header.Values(name); !reflect.DeepEqual(got, values) {
					t.Errorf("%s = %q, want %q", name, got, values)
				}
			}
		}
	})
}
