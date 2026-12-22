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

const pluginName = "realip"

// Documentation ranges standing in for two CDNs. cloudflareClient is a visitor whose address belongs to the second one.
const (
	akamaiPeer       = "198.51.100.10:443"
	cloudflarePeer   = "192.0.2.10:443"
	directPeer       = "203.0.113.7:5555"
	cloudflareClient = "192.0.2.50"
)

func testConfig() *Config {
	cfg := CreateConfig()
	cfg.RewriteRemoteAddr = true
	cfg.Sources = []SourceConfig{
		{Name: "akamai", TrustedIPs: []string{"# from a ConfigMap\n198.51.100.0/24\n2001:db8:ed9e::/48\n"}, Headers: []string{"True-Client-IP"}},
		{Name: "cloudflare", TrustedIPs: []string{"192.0.2.0/24"}, Headers: []string{"CF-Connecting-IP"}},
	}
	return cfg
}

// serve sends a request through the plugin. The first result is what the next handler receives, or nil if it is not
// called. The second one is the original request, which is what the access log of Traefik reads.
func serve(t *testing.T, cfg *Config, peer string, headers http.Header) (*http.Request, *http.Request, *httptest.ResponseRecorder) {
	t.Helper()
	var received *http.Request
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { received = r })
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
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return received, req, rec
}

func TestCreateConfig(t *testing.T) {
	want := &Config{
		Enabled:           true,
		ClientIPHeader:    "X-Real-IP",
		DiagnosticsHeader: "X-Real-IP-Diagnostics",
		AllowDirect:       true,
		RejectStatusCode:  403,
	}
	if got := CreateConfig(); !reflect.DeepEqual(got, want) {
		t.Errorf("CreateConfig() = %+v, want %+v", got, want)
	}
}

func TestNewWithoutHandlerOrConfig(t *testing.T) {
	if _, err := New(context.Background(), nil, testConfig(), pluginName); err == nil {
		t.Error("New accepted a nil handler")
	}
	if _, err := New(context.Background(), http.NotFoundHandler(), nil, pluginName); err == nil {
		t.Error("New accepted a nil config")
	}
}

func TestDisabled(t *testing.T) {
	// The rest of the configuration is not checked, so that the plugin can always be switched off.
	received, _, _ := serve(t, &Config{}, akamaiPeer, http.Header{"X-Real-Ip": {"1.1.1.1"}, "True-Client-Ip": {"203.0.113.7"}})
	if received == nil || received.Header.Get("X-Real-IP") != "1.1.1.1" || received.RemoteAddr != akamaiPeer {
		t.Errorf("the request was changed: %+v", received)
	}
	if got := received.Header.Get("X-Real-IP-Diagnostics"); got != "" {
		t.Errorf("X-Real-IP-Diagnostics = %q, want none", got)
	}
}

func TestAcceptedLimits(t *testing.T) {
	for _, status := range []int{400, 599} {
		cfg := testConfig()
		cfg.RejectStatusCode = status
		cfg.Sources[0].Name = "akamai_2-b"
		if _, err := New(context.Background(), http.NotFoundHandler(), cfg, pluginName); err != nil {
			t.Errorf("rejectStatusCode %d: %v", status, err)
		}
	}
}

func TestErrorNamesRemovedOptions(t *testing.T) {
	_, err := New(context.Background(), http.NotFoundHandler(), CreateConfig(), pluginName)
	if err == nil {
		t.Fatal("New accepted a configuration without sources")
	}
	for _, option := range []string{
		"trustAll", "trustedIPs", "processHeaders", "depth", "strategy", "clientAddress", "headerName", "trustedHeader", "forceOverwrite",
	} {
		if !strings.Contains(err.Error(), option) {
			t.Errorf("the error does not mention %s: %v", option, err)
		}
	}
}

func TestValidation(t *testing.T) {
	tests := map[string]struct {
		change func(*Config)
		want   string
	}{
		"no sources":                {func(c *Config) { c.Sources = nil }, "#upgrading"},
		"empty client header":       {func(c *Config) { c.ClientIPHeader = "" }, "clientIPHeader"},
		"invalid client header":     {func(c *Config) { c.ClientIPHeader = "X-Real-IP " }, "clientIPHeader"},
		"invalid diagnostics":       {func(c *Config) { c.DiagnosticsHeader = "a,b" }, "diagnosticsHeader"},
		"same header twice":         {func(c *Config) { c.DiagnosticsHeader = "x-real-ip" }, "cannot be the same header"},
		"same header, variant":      {func(c *Config) { c.DiagnosticsHeader = "X_Real_IP" }, "cannot be the same header"},
		"diagnostics as an address": {func(c *Config) { c.ClientIPHeader, c.DiagnosticsHeader = "X-Client-IP", "X-Real-IP" }, "diagnosticsHeader cannot be"},
		"status code too low":       {func(c *Config) { c.RejectStatusCode = 399 }, "rejectStatusCode"},
		"status code too high":      {func(c *Config) { c.RejectStatusCode = 600 }, "rejectStatusCode"},
		"unnamed source":            {func(c *Config) { c.Sources[0].Name = "" }, `sources[0] "": name`},
		"name breaks the format":    {func(c *Config) { c.Sources[0].Name = "a, action=rejected" }, "name is required"},
		"reserved name":             {func(c *Config) { c.Sources[0].Name = "Direct" }, `sources[0] "Direct": name is reserved`},
		"repeated name":             {func(c *Config) { c.Sources[1].Name = "akamai" }, `sources[1] "akamai": name is reserved or already used`},
		"source without ranges":     {func(c *Config) { c.Sources[1].TrustedIPs = []string{"# empty\n"} }, `sources[1] "cloudflare": trustedIPs`},
		"source, invalid range":     {func(c *Config) { c.Sources[0].TrustedIPs = []string{"198.51.100.0/99"} }, `sources[0] "akamai"`},
		"required without headers":  {func(c *Config) { c.Sources[0].Headers, c.Sources[0].RequireHeader = nil, true }, "requireHeader needs headers"},
		"unknown options":           {func(c *Config) { c.Unknown = map[string]interface{}{"b": 1, "allowDirects": false} }, "unknown options: allowDirects, b."},
		"unknown source option":     {func(c *Config) { c.Sources[1].Unknown = map[string]interface{}{"trustedIP": ""} }, `sources[1] "cloudflare": unknown options: trustedIP.`},
		"same range twice":          {func(c *Config) { c.Sources[1].TrustedIPs = []string{"198.51.100.9/24"} }, `198.51.100.0/24 is already in the source "akamai"`},
		"kept header, not managed":  {func(c *Config) { c.Sources[0].KeepForwardedHeaders = []string{"X-Forwarded-User"} }, "keepForwardedHeaders cannot contain"},
		"kept X-Real-IP":            {func(c *Config) { c.Sources[0].KeepForwardedHeaders = []string{"X-Real-IP"} }, "keepForwardedHeaders cannot contain"},
		"source, unnamed header":    {func(c *Config) { c.Sources[0].Headers = []string{""} }, "not a valid header name"},
		"source, old clientAddress": {func(c *Config) { c.Sources[0].Headers = []string{"True-Client-IP", "ClientAddress"} }, "remove clientAddress"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := testConfig()
			tt.change(cfg)
			_, err := New(context.Background(), http.NotFoundHandler(), cfg, pluginName)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestSharedSources(t *testing.T) {
	first, err := sharedSources(testConfig().Sources)
	if err != nil {
		t.Fatal(err)
	}
	same, _ := sharedSources(testConfig().Sources)
	if &first[0] != &same[0] {
		t.Error("the same configuration was built twice")
	}
	changed := testConfig().Sources
	changed[0].RequireHeader = true
	other, _ := sharedSources(changed)
	if !other[0].requireHeader || first[0].requireHeader {
		t.Error("two configurations share their sources")
	}
	for i := 0; i < 3*maxPreparedSources; i++ {
		changed[0].TrustedIPs = []string{net.IPv4(10, 0, 0, byte(i)).String()}
		if _, err := sharedSources(changed); err != nil {
			t.Fatal(err)
		}
	}
	if len(preparedSources) > maxPreparedSources {
		t.Errorf("%d configurations are stored, want %d at most", len(preparedSources), maxPreparedSources)
	}
}
