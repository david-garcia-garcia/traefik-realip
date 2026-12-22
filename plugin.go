package traefik_realip

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/david-garcia-garcia/traefik-middleware-utilities/iplookup"
)

const (
	// directSource is the source reported for connections that match no SourceConfig.
	directSource = "direct"

	upgradeURL = "https://github.com/david-garcia-garcia/traefik-realip#upgrading"
)

// SourceConfig ties headers to the proxies that are allowed to send them.
type SourceConfig struct {
	Name       string   `json:"name,omitempty"`       // Identifies the source in the diagnostics header and in errors
	TrustedIPs []string `json:"trustedIPs,omitempty"` // CIDR blocks of the proxies of this source, see parseTrustedIPs
	Headers    []string `json:"headers,omitempty"`    // Headers read when the connection comes from TrustedIPs, in order
}

// Config defines the plugin configuration.
type Config struct {
	Enabled bool `json:"enabled,omitempty"` // Enable/disable the plugin

	// ClientIPHeader receives the client IP. It is always written, so a value sent by the client never survives.
	ClientIPHeader string `json:"clientIPHeader,omitempty"`

	// DiagnosticsHeader receives how the client IP was chosen, see decision.diagnostics. Empty disables it.
	DiagnosticsHeader string `json:"diagnosticsHeader,omitempty"`

	// RewriteRemoteAddr also replaces req.RemoteAddr with the client IP, for everything that runs after the plugin.
	RewriteRemoteAddr bool `json:"rewriteRemoteAddr,omitempty"`

	// AllowDirect accepts connections that match no source. When it is false they get RejectStatusCode.
	AllowDirect      bool `json:"allowDirect,omitempty"`
	RejectStatusCode int  `json:"rejectStatusCode,omitempty"`

	// Sources are the proxies in front of Traefik. The address of the connection selects the first source that
	// contains it, and only its headers are read. Any other connection is direct traffic.
	Sources []SourceConfig `json:"sources,omitempty"`
}

// CreateConfig creates the default plugin configuration.
func CreateConfig() *Config {
	return &Config{
		Enabled:           true,
		ClientIPHeader:    "X-Real-IP",
		DiagnosticsHeader: "X-Real-IP-Diagnostics",
		AllowDirect:       true,
		RejectStatusCode:  http.StatusForbidden,
	}
}

// source is a SourceConfig ready to use.
type source struct {
	name       string
	trustedIPs *iplookup.Helper
	headers    []string
}

// Plugin holds the plugin instance data.
type Plugin struct {
	next              http.Handler
	clientIPHeader    string
	diagnosticsHeader string
	rewriteRemote     bool
	allowDirect       bool
	rejectStatusCode  int
	sources           []source
}

// New creates a new plugin instance.
func New(_ context.Context, next http.Handler, cfg *Config, name string) (http.Handler, error) {
	if next == nil {
		return nil, fmt.Errorf("%s: no next handler provided", name)
	}
	if cfg == nil {
		return nil, fmt.Errorf("%s: no config provided", name)
	}
	if !cfg.Enabled {
		return next, nil
	}

	if err := validateOutput(cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	sources, err := newSources(cfg.Sources)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	return &Plugin{
		next:              next,
		clientIPHeader:    cfg.ClientIPHeader,
		diagnosticsHeader: cfg.DiagnosticsHeader,
		rewriteRemote:     cfg.RewriteRemoteAddr,
		allowDirect:       cfg.AllowDirect,
		rejectStatusCode:  cfg.RejectStatusCode,
		sources:           sources,
	}, nil
}

// validateOutput checks the options about what the plugin writes.
func validateOutput(cfg *Config) error {
	if !isToken(cfg.ClientIPHeader) {
		return fmt.Errorf("clientIPHeader %q is not a valid header name", cfg.ClientIPHeader)
	}
	if cfg.DiagnosticsHeader != "" && !isToken(cfg.DiagnosticsHeader) {
		return fmt.Errorf("diagnosticsHeader %q is not a valid header name", cfg.DiagnosticsHeader)
	}
	if strings.EqualFold(cfg.ClientIPHeader, cfg.DiagnosticsHeader) {
		return fmt.Errorf("clientIPHeader and diagnosticsHeader cannot be the same header")
	}
	if cfg.RejectStatusCode < 400 || cfg.RejectStatusCode > 599 {
		return fmt.Errorf("rejectStatusCode %d must be between 400 and 599", cfg.RejectStatusCode)
	}
	return nil
}

// newSources validates the sources and prepares their lookups.
func newSources(configs []SourceConfig) ([]source, error) {
	if len(configs) == 0 {
		// Traefik ignores unknown options, so this is also what a configuration written for an older version gets.
		return nil, fmt.Errorf("sources cannot be empty. trustAll, trustedIPs, processHeaders, depth, strategy, "+
			"clientAddress, headerName, trustedHeader and forceOverwrite no longer exist, see %s", upgradeURL)
	}

	names := map[string]bool{directSource: true}
	sources := make([]source, 0, len(configs))
	for i, cfg := range configs {
		label := fmt.Sprintf("sources[%d] %q", i, cfg.Name)

		if !isToken(cfg.Name) {
			return nil, fmt.Errorf("%s: name is required, with only letters, digits, - and _", label)
		}
		key := strings.ToLower(cfg.Name)
		if names[key] {
			return nil, fmt.Errorf("%s: name is reserved or already used by another source", label)
		}
		names[key] = true

		trustedIPs, err := newTrustedIPs(cfg.TrustedIPs)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
		headers, err := parseHeaders(cfg.Headers)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}

		sources = append(sources, source{name: cfg.Name, trustedIPs: trustedIPs, headers: headers})
	}
	return sources, nil
}

// parseHeaders validates the header names of a source. Traefik splits "A, B" on the comma and keeps the space.
func parseHeaders(entries []string) ([]string, error) {
	if len(entries) == 0 {
		return nil, fmt.Errorf("headers cannot be empty")
	}
	headers := make([]string, 0, len(entries))
	for _, entry := range entries {
		header := strings.TrimSpace(entry)
		if !isToken(header) {
			return nil, fmt.Errorf("%q is not a valid header name", header)
		}
		// It was a special name in older versions. Now it would be a header that the visitor can send.
		if strings.EqualFold(header, "clientAddress") {
			return nil, fmt.Errorf("remove clientAddress from headers, the address of the connection is always the last resort")
		}
		headers = append(headers, header)
	}
	return headers, nil
}

// isToken reports whether s can be written in the diagnostics header without breaking its format.
func isToken(s string) bool {
	return s != "" && strings.IndexFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	}) < 0
}

// newTrustedIPs returns the lookup for the CIDRs in entries.
func newTrustedIPs(entries []string) (*iplookup.Helper, error) {
	cidrs, err := parseTrustedIPs(entries)
	if err != nil {
		return nil, fmt.Errorf("failed to parse trustedIPs: %w", err)
	}
	if len(cidrs) == 0 {
		return nil, fmt.Errorf("trustedIPs cannot be empty")
	}
	helper := iplookup.New()
	for _, cidr := range cidrs {
		if err := helper.AddCIDR(cidr, ""); err != nil {
			return nil, fmt.Errorf("failed to parse trustedIPs: %w", err)
		}
	}
	return helper, nil
}

// parseTrustedIPs returns the CIDRs in entries. Besides one CIDR per entry it accepts a block of text, such as the
// value of a ConfigMap key: CIDRs separated by line breaks, spaces or commas, with # comments up to the end of the line.
//
// Traefik splits a string on commas before the plugin sees it, comments included, so the entries are joined back
// first. That makes a CIDR after a comma inside a comment ambiguous ("# old, 10.0.0.0/8" and the two-entry list
// ["1.1.1.1/32 # dns", "10.0.0.0/8"] look alike). It is an error, so that no range is trusted or dropped silently.
func parseTrustedIPs(entries []string) ([]string, error) {
	var cidrs []string
	for _, line := range strings.Split(strings.Join(entries, ","), "\n") {
		comment := ""
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line, comment = line[:i], line[i+1:]
		}
		for i, part := range strings.Split(comment, ",") {
			fields := strings.Fields(part)
			if i == 0 || len(fields) == 0 {
				continue
			}
			if _, _, err := net.ParseCIDR(fields[0]); err == nil {
				return nil, fmt.Errorf("CIDR %q follows a comma inside a comment, put it on its own line", fields[0])
			}
		}
		cidrs = append(cidrs, strings.Fields(strings.ReplaceAll(line, ",", " "))...)
	}
	return cidrs, nil
}

// decision is the client IP of a request and how it was chosen.
type decision struct {
	clientIP string
	peer     string // address of the connection
	source   string // SourceConfig.Name, or directSource
	header   string // header that gave clientIP, or empty when it is the address of the connection
	rejected bool
}

// diagnostics describes the decision as "key=value" pairs separated by ", ". Keys can be added, but the meaning of
// the existing ones cannot change. It must never contain text sent by the client.
func (d decision) diagnostics() string {
	value := "source=" + d.source
	if d.header != "" {
		value += ", ip=" + d.header
	} else {
		value += ", ip=connection"
		if d.source != directSource {
			value += ", reason=no-valid-header"
		}
	}
	if d.rejected {
		value += ", action=rejected"
	}
	// The only place where it is left after rewriteRemoteAddr.
	return value + ", peer=" + d.peer
}

// ServeHTTP implements the http.Handler interface.
func (p *Plugin) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	result := p.resolve(req)

	if result.source == directSource {
		resetForwardedHeaders(req, result.clientIP)
	}

	// Written before rejecting too: the access log reads the headers of the request when it ends.
	req.Header.Set(p.clientIPHeader, result.clientIP)
	if p.diagnosticsHeader != "" {
		req.Header.Set(p.diagnosticsHeader, result.diagnostics())
	}

	if result.rejected {
		http.Error(rw, http.StatusText(p.rejectStatusCode), p.rejectStatusCode)
		return
	}

	if p.rewriteRemote && result.header != "" {
		rewriteRemoteAddr(req, result.clientIP)
	}

	p.next.ServeHTTP(rw, req)
}

// resolve chooses the client IP from the address of the connection and the headers of its source.
func (p *Plugin) resolve(req *http.Request) decision {
	peer, _, _ := strings.Cut(cleanIPAddress(req.RemoteAddr), "%") // without the zone of a link-local IPv6 address
	peerIP := net.ParseIP(peer)
	for _, src := range p.sources {
		if !containsIP(src.trustedIPs, peerIP) {
			continue
		}
		// Only the first match is used: reading the headers of another source would let a visitor who comes
		// through one proxy send the header of the other.
		for _, header := range src.headers {
			if ip := rightmostUntrusted(req.Header.Values(header), src.trustedIPs); ip != "" {
				return decision{clientIP: ip, peer: peer, source: src.name, header: header}
			}
		}
		return decision{clientIP: peer, peer: peer, source: src.name}
	}
	return decision{clientIP: peer, peer: peer, source: directSource, rejected: !p.allowDirect}
}

// rewriteRemoteAddr replaces req.RemoteAddr with clientIP, unless it is already the peer. The client's source port
// is unknown behind a proxy, so the port is set to 0: the value has to stay in host:port form because the consumers
// split it.
func rewriteRemoteAddr(req *http.Request, clientIP string) {
	if peer := net.ParseIP(cleanIPAddress(req.RemoteAddr)); peer.Equal(net.ParseIP(clientIP)) {
		return
	}
	req.RemoteAddr = net.JoinHostPort(clientIP, "0")
}

// containsIP reports whether ip is in trustedIPs. A nil ip (unparsable address) never is.
func containsIP(trustedIPs *iplookup.Helper, ip net.IP) bool {
	if ip == nil {
		return false
	}
	trusted, _, _, err := trustedIPs.Contains(ip)
	return err == nil && trusted
}

// rightmostUntrusted walks the header from the right and returns the first IP that is not in trustedIPs.
// Every proxy appends the address it received the connection from, so everything to the left of that IP was
// written by someone we do not trust. All the field lines of the header are read, in order, as a single list.
// A header with a single address is the simplest case of the same walk.
//
// When every hop is trusted the request started inside the proxy chain (a health check, for example) and the
// leftmost hop is returned. It returns "" when there are no hops or when the walk reaches a hop that is not an
// IP address: going further left would mean reading data the client may have written.
func rightmostUntrusted(lines []string, trustedIPs *iplookup.Helper) string {
	hops := strings.Split(strings.Join(lines, ","), ",")
	leftmost := ""
	for i := len(hops) - 1; i >= 0; i-- {
		if strings.TrimSpace(hops[i]) == "" {
			continue
		}
		ip := net.ParseIP(cleanIPAddress(hops[i]))
		if ip == nil {
			return ""
		}
		leftmost = ip.String()
		if !containsIP(trustedIPs, ip) {
			return leftmost
		}
	}
	return leftmost
}

// cleanIPAddress removes whitespace and the port from an address.
func cleanIPAddress(address string) string {
	address = strings.TrimSpace(address)
	if host, _, err := net.SplitHostPort(address); err == nil {
		return host
	}
	return address
}
