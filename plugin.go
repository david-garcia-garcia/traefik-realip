package traefik_realip

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"reflect"
	"strings"

	"github.com/david-garcia-garcia/traefik-middleware-utilities/iplookup"
)

const (
	// clientAddressHeader is the synthetic header that maps to req.RemoteAddr.
	clientAddressHeader = "clientAddress"

	// StrategyDepth picks the IP at a fixed position (HeaderConfig.Depth). It is the default.
	StrategyDepth = "Depth"
	// StrategyRightmostUntrusted walks the header from the right, skips the IPs in Config.TrustedIPs
	// and picks the first one that is not trusted. HeaderConfig.Depth is ignored.
	StrategyRightmostUntrusted = "RightmostUntrusted"
)

// HeaderConfig defines a header to process and how to pick one IP from it.
type HeaderConfig struct {
	HeaderName string `json:"headerName"`         // Name of the header to check
	Depth      int    `json:"depth"`              // Depth for IP extraction: -1 = leftmost, 0 = rightmost, 1 = second from right, etc.
	Strategy   string `json:"strategy,omitempty"` // StrategyDepth (default when empty) or StrategyRightmostUntrusted
}

// SourceConfig ties headers to the proxies that are allowed to send them.
type SourceConfig struct {
	Name           string         `json:"name,omitempty"`           // Identifies the source in configuration errors
	TrustedIPs     []string       `json:"trustedIPs,omitempty"`     // CIDR blocks of the proxies of this source, see parseTrustedIPs
	ProcessHeaders []HeaderConfig `json:"processHeaders,omitempty"` // Headers read when the connection comes from TrustedIPs, in order
}

// Config defines the plugin configuration.
type Config struct {
	// Core settings
	Enabled bool `json:"enabled,omitempty"` // Enable/disable the plugin

	// Header configuration
	HeaderName     string         `json:"headerName,omitempty"`     // Header name where IP will be populated
	ProcessHeaders []HeaderConfig `json:"processHeaders,omitempty"` // List of headers to process with depth configuration
	ForceOverwrite bool           `json:"forceOverwrite,omitempty"` // Always set the header, even if empty (to prevent header spoofing)

	// RewriteRemoteAddr also replaces req.RemoteAddr with the resolved IP, for everything that runs after the plugin.
	// Requires TrustAll to be false.
	RewriteRemoteAddr bool `json:"rewriteRemoteAddr,omitempty"`

	// Trust configuration
	TrustAll      bool     `json:"trustAll,omitempty"`      // Trust all sources (default: false)
	TrustedIPs    []string `json:"trustedIPs,omitempty"`    // CIDR blocks of trusted proxy IPs (required if trustAll is false), see parseTrustedIPs
	TrustedHeader string   `json:"trustedHeader,omitempty"` // Header name for trust indication (e.g., "X-Is-Trusted")

	// Sources replaces TrustedIPs and ProcessHeaders when several kinds of proxies, or direct traffic, share an
	// entrypoint. The address of the connection selects one source and only its headers are read. Any other
	// connection is direct traffic. Requires TrustAll to be false.
	Sources []SourceConfig `json:"sources,omitempty"`
}

// CreateConfig creates the default plugin configuration.
func CreateConfig() *Config {
	return &Config{
		Enabled:        true,
		HeaderName:     "X-Real-IP",
		ProcessHeaders: defaultProcessHeaders(),
		ForceOverwrite: true,
		TrustAll:       true,       // Default: trust all (backward compatibility)
		TrustedIPs:     []string{}, // Empty by default
		TrustedHeader:  "",         // Empty by default (no trust header)
	}
}

func defaultProcessHeaders() []HeaderConfig {
	return []HeaderConfig{
		{HeaderName: "X-Forwarded-For", Depth: -1},
		{HeaderName: "X-Real-IP", Depth: -1},
		{HeaderName: "CF-Connecting-IP", Depth: -1},
		{HeaderName: clientAddressHeader, Depth: -1},
	}
}

// source is a SourceConfig ready to use.
type source struct {
	trustedIPs     *iplookup.Helper
	processHeaders []HeaderConfig
}

// Plugin holds the plugin instance data.
type Plugin struct {
	next           http.Handler
	name           string
	enabled        bool
	headerName     string
	processHeaders []HeaderConfig
	forceOverwrite bool
	rewriteRemote  bool
	trustAll       bool
	trustedIPs     *iplookup.Helper
	trustedHeader  string
	sources        []source
}

// New creates a new plugin instance.
func New(ctx context.Context, next http.Handler, cfg *Config, name string) (http.Handler, error) {
	if next == nil {
		return nil, fmt.Errorf("%s: no next handler provided", name)
	}

	if cfg == nil {
		return nil, fmt.Errorf("%s: no config provided", name)
	}

	// Validate configuration
	if cfg.Enabled && cfg.HeaderName == "" {
		return nil, fmt.Errorf("%s: headerName cannot be empty when plugin is enabled", name)
	}

	if cfg.Enabled && len(cfg.ProcessHeaders) == 0 {
		return nil, fmt.Errorf("%s: processHeaders cannot be empty when plugin is enabled", name)
	}

	// Validate trust configuration - if trustAll is false, trustedIPs must be provided
	var trustedCIDRs []string
	if !cfg.TrustAll {
		var err error
		if trustedCIDRs, err = parseTrustedIPs(cfg.TrustedIPs); err != nil {
			return nil, fmt.Errorf("%s: failed to parse trusted IPs: %w", name, err)
		}
	}
	if cfg.Enabled && !cfg.TrustAll && len(cfg.Sources) == 0 && len(trustedCIDRs) == 0 {
		return nil, fmt.Errorf("%s: trustedIPs cannot be empty when trustAll is false", name)
	}

	// Before validateResolution, whose errors recommend options that cannot be combined with sources.
	var sources []source
	if cfg.Enabled {
		var err error
		if sources, err = newSources(cfg); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if err = validateResolution(cfg); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}

	// Initialize trusted IPs lookup helper
	trustedIPs, err := newTrustedIPs(trustedCIDRs)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to parse trusted IPs: %w", name, err)
	}

	plugin := &Plugin{
		next:           next,
		name:           name,
		enabled:        cfg.Enabled,
		headerName:     cfg.HeaderName,
		processHeaders: cfg.ProcessHeaders,
		forceOverwrite: cfg.ForceOverwrite,
		rewriteRemote:  cfg.RewriteRemoteAddr,
		trustAll:       cfg.TrustAll,
		trustedIPs:     trustedIPs,
		trustedHeader:  cfg.TrustedHeader,
		sources:        sources,
	}

	return plugin, nil
}

// newTrustedIPs returns the lookup for cidrs, or nil when there are none.
func newTrustedIPs(cidrs []string) (*iplookup.Helper, error) {
	if len(cidrs) == 0 {
		return nil, nil
	}
	helper := iplookup.New()
	for _, cidr := range cidrs {
		if err := helper.AddCIDR(cidr, ""); err != nil {
			return nil, err
		}
	}
	return helper, nil
}

// newSources validates cfg.Sources and prepares their lookups. The options that sources replace are rejected
// instead of ignored: a leftover one means that the configuration does not do what it says.
func newSources(cfg *Config) ([]source, error) {
	if len(cfg.Sources) == 0 {
		return nil, nil
	}
	if cfg.TrustAll {
		return nil, fmt.Errorf("sources requires trustAll: false")
	}
	if len(cfg.TrustedIPs) > 0 {
		return nil, fmt.Errorf("trustedIPs cannot be combined with sources, move it to a source")
	}
	if !reflect.DeepEqual(cfg.ProcessHeaders, defaultProcessHeaders()) {
		return nil, fmt.Errorf("processHeaders cannot be combined with sources, move it to a source")
	}

	sources := make([]source, 0, len(cfg.Sources))
	for i, sourceCfg := range cfg.Sources {
		label := fmt.Sprintf("sources[%d] %q", i, sourceCfg.Name)

		cidrs, err := parseTrustedIPs(sourceCfg.TrustedIPs)
		if err != nil {
			return nil, fmt.Errorf("%s: failed to parse trusted IPs: %w", label, err)
		}
		if len(cidrs) == 0 {
			return nil, fmt.Errorf("%s: trustedIPs cannot be empty", label)
		}
		trustedIPs, err := newTrustedIPs(cidrs)
		if err != nil {
			return nil, fmt.Errorf("%s: failed to parse trusted IPs: %w", label, err)
		}

		if len(sourceCfg.ProcessHeaders) == 0 {
			return nil, fmt.Errorf("%s: processHeaders cannot be empty", label)
		}
		for _, header := range sourceCfg.ProcessHeaders {
			if header.HeaderName == "" {
				return nil, fmt.Errorf("%s: headerName cannot be empty", label)
			}
		}
		if err := validateStrategies(sourceCfg.ProcessHeaders, false); err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}

		sources = append(sources, source{trustedIPs: trustedIPs, processHeaders: sourceCfg.ProcessHeaders})
	}
	return sources, nil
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

// validateResolution rejects unknown strategies and the options that are unsafe or meaningless with trustAll.
func validateResolution(cfg *Config) error {
	if err := validateStrategies(cfg.ProcessHeaders, cfg.TrustAll); err != nil {
		return err
	}

	// With trustAll any client could choose the address that ipAllowList and rateLimit see.
	if cfg.RewriteRemoteAddr && cfg.TrustAll {
		return fmt.Errorf("rewriteRemoteAddr requires trustAll: false and trustedIPs")
	}
	return nil
}

// validateStrategies rejects unknown strategies, and RightmostUntrusted with trustAll.
func validateStrategies(headers []HeaderConfig, trustAll bool) error {
	for _, header := range headers {
		switch header.Strategy {
		case "", StrategyDepth:
		case StrategyRightmostUntrusted:
			if trustAll {
				return fmt.Errorf("strategy %s on header %q requires trustAll: false and trustedIPs",
					StrategyRightmostUntrusted, header.HeaderName)
			}
		default:
			return fmt.Errorf("invalid strategy %q on header %q, must be %s or %s",
				header.Strategy, header.HeaderName, StrategyDepth, StrategyRightmostUntrusted)
		}
	}
	return nil
}

// ServeHTTP implements the http.Handler interface.
func (p *Plugin) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	if !p.enabled {
		p.next.ServeHTTP(rw, req)
		return
	}

	realIP, isTrusted := p.resolve(req)

	// Set trust header if configured
	if p.trustedHeader != "" {
		if isTrusted {
			req.Header.Set(p.trustedHeader, "yes")
		} else {
			req.Header.Set(p.trustedHeader, "no")
		}
	}

	// Always set the header if forceOverwrite is true, even if empty
	// This prevents clients from spoofing the header
	if p.forceOverwrite || realIP != "" {
		req.Header.Set(p.headerName, realIP)
	}

	if p.rewriteRemote {
		p.rewriteRemoteAddr(req, realIP)
	}

	p.next.ServeHTTP(rw, req)
}

// resolve returns the client IP and whether the connection comes from a trusted proxy.
func (p *Plugin) resolve(req *http.Request) (string, bool) {
	if len(p.sources) == 0 {
		isTrusted := p.isRequestTrusted(req)
		return p.extractRealIP(req, isTrusted), isTrusted
	}

	peer := p.cleanIPAddress(req.RemoteAddr)
	peerIP := net.ParseIP(peer)
	for _, src := range p.sources {
		if !containsIP(src.trustedIPs, peerIP) {
			continue
		}
		// Only the first match is used: reading the headers of another source would let a visitor who comes
		// through one proxy send the header of the other.
		for i := range src.processHeaders {
			if ip := net.ParseIP(p.firstHeaderIP(req, src.processHeaders[i:i+1], src.trustedIPs)); ip != nil {
				return ip.String(), true
			}
		}
		return peer, true
	}
	return peer, false
}

// rewriteRemoteAddr replaces req.RemoteAddr with realIP. It does nothing when realIP is not an IP address or
// is already the peer. The client's source port is unknown behind a proxy, so the port is set to 0: the value
// has to stay in host:port form because the consumers split it.
func (p *Plugin) rewriteRemoteAddr(req *http.Request, realIP string) {
	ip := net.ParseIP(realIP)
	if ip == nil {
		return
	}
	if peer := net.ParseIP(p.cleanIPAddress(req.RemoteAddr)); peer != nil && peer.Equal(ip) {
		return
	}
	req.RemoteAddr = net.JoinHostPort(ip.String(), "0")
}

// isRequestTrusted checks if the request comes from a trusted source based on RemoteAddr
func (p *Plugin) isRequestTrusted(req *http.Request) bool {
	// If trustAll is enabled, trust all requests
	if p.trustAll {
		return true
	}

	// If no trusted IPs configured (and trustAll is false), don't trust any requests
	if p.trustedIPs == nil {
		return false
	}

	// Extract IP from RemoteAddr
	clientIP := p.cleanIPAddress(req.RemoteAddr)
	if clientIP == "" {
		return false
	}

	return p.isTrustedIP(net.ParseIP(clientIP))
}

// isTrustedIP reports whether ip is in trustedIPs. A nil ip (unparsable address) is never trusted.
func (p *Plugin) isTrustedIP(ip net.IP) bool {
	return containsIP(p.trustedIPs, ip)
}

// containsIP reports whether ip is in trustedIPs. It is false when either of them is nil.
func containsIP(trustedIPs *iplookup.Helper, ip net.IP) bool {
	if trustedIPs == nil || ip == nil {
		return false
	}
	trusted, _, _, err := trustedIPs.Contains(ip)
	return err == nil && trusted
}

// rightmostUntrusted walks the header from the right and returns the first IP that is not in trustedIPs.
// Every proxy appends the address it received the connection from, so everything to the left of that IP was
// written by someone we do not trust. All the field lines of the header are read, in order, as a single list.
//
// When every hop is trusted the request started inside the proxy chain (a health check, for example) and the
// leftmost hop is returned. It returns "" when there are no hops or when the walk reaches a hop that is not an
// IP address: going further left would mean reading data the client may have written.
func (p *Plugin) rightmostUntrusted(lines []string, trustedIPs *iplookup.Helper) string {
	hops := strings.Split(strings.Join(lines, ","), ",")
	leftmost := ""
	for i := len(hops) - 1; i >= 0; i-- {
		hop := p.cleanIPAddress(hops[i])
		if hop == "" {
			continue
		}
		ip := net.ParseIP(hop)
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

// extractRealIP processes the configured headers in order and returns the first valid IP address found.
// Special synthetic header "clientAddress" maps to req.RemoteAddr for direct access to the connection's remote address.
// If isTrusted is false, only the clientAddress synthetic header will be processed.
func (p *Plugin) extractRealIP(req *http.Request, isTrusted bool) string {
	headers := p.processHeaders
	if !isTrusted && p.trustedIPs != nil {
		headers = nil
		for _, header := range p.processHeaders {
			if header.HeaderName == clientAddressHeader {
				headers = append(headers, header)
			}
		}
	}
	return p.firstHeaderIP(req, headers, p.trustedIPs)
}

// firstHeaderIP returns the address selected by the first of headers that has one. RightmostUntrusted skips trustedIPs.
func (p *Plugin) firstHeaderIP(req *http.Request, headers []HeaderConfig, trustedIPs *iplookup.Helper) string {
	for _, headerConfig := range headers {
		var headerValue string

		// Handle synthetic "clientAddress" header
		if headerConfig.HeaderName == clientAddressHeader {
			headerValue = req.RemoteAddr
		} else {
			if headerConfig.Strategy == StrategyRightmostUntrusted {
				if ip := p.rightmostUntrusted(req.Header.Values(headerConfig.HeaderName), trustedIPs); ip != "" {
					return ip
				}
				continue
			}
			headerValue = req.Header.Get(headerConfig.HeaderName)
			if len(p.sources) > 0 {
				// A proxy may add its line after one sent by the client, so the rightmost value is in the last line.
				headerValue = strings.Join(req.Header.Values(headerConfig.HeaderName), ",")
			}
		}

		if headerValue == "" {
			continue
		}

		// Process comma-separated IPs in the header with depth logic
		ips := strings.Split(headerValue, ",")

		// Clean all IPs first
		var cleanIPs []string
		for _, ip := range ips {
			cleanIP := p.cleanIPAddress(ip)
			if cleanIP != "" {
				cleanIPs = append(cleanIPs, cleanIP)
			}
		}

		if len(cleanIPs) == 0 {
			continue
		}

		// Apply depth logic
		var selectedIP string
		if headerConfig.Depth < 0 {
			// Any negative depth means leftmost (first) IP
			selectedIP = cleanIPs[0]
		} else {
			// Depth from rightmost: 0 = rightmost, 1 = second from right, etc.
			rightIndex := len(cleanIPs) - 1 - headerConfig.Depth
			if rightIndex >= 0 && rightIndex < len(cleanIPs) {
				selectedIP = cleanIPs[rightIndex]
			} else {
				// Depth out of bounds, skip this header
				continue
			}
		}

		if selectedIP != "" {
			return selectedIP
		}
	}

	return ""
}

// cleanIPAddress removes whitespace and port numbers from IP addresses.
func (p *Plugin) cleanIPAddress(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return ""
	}

	// Remove port if present (e.g., "192.168.1.1:8080" -> "192.168.1.1")
	host, _, err := net.SplitHostPort(ip)
	if err == nil {
		return host
	}

	// If SplitHostPort fails, it means there's no port, return the original IP
	return ip
}
