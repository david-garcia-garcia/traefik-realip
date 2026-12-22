package traefik_realip

import (
	"net"
	"net/http"
	"strings"
)

// forwardedHeaders are the headers that Traefik deletes when the entrypoint does not trust the connection.
// X-Forwarded-Server is not here because Traefik always overwrites it.
var forwardedHeaders = map[string]bool{
	"X-Forwarded-For":                  true,
	"X-Forwarded-Host":                 true,
	"X-Forwarded-Method":               true,
	"X-Forwarded-Port":                 true,
	"X-Forwarded-Prefix":               true,
	"X-Forwarded-Proto":                true,
	"X-Forwarded-Scheme":               true,
	"X-Forwarded-Tls-Client-Cert":      true,
	"X-Forwarded-Tls-Client-Cert-Info": true,
	"X-Forwarded-Uri":                  true,
	"X-Real-Ip":                        true,
	"X-Scheme":                         true,
}

// aliasCharacters are the characters, other than letters, digits and dashes, that a header name can have. Go keeps
// X_Real_Ip and X.Real.Ip as different headers, but many backends read both as X-Real-Ip.
var aliasCharacters = strings.NewReplacer("_", "-", ".", "-", "!", "-", "#", "-", "$", "-", "%", "-", "&", "-", "'", "-",
	"*", "-", "+", "-", "^", "-", "`", "-", "|", "-", "~", "-")

// plainName returns the header that a backend may read when it receives name.
func plainName(name string) string {
	return http.CanonicalHeaderKey(aliasCharacters.Replace(name))
}

// cleanHeaders deletes everything that the visitor could have forged and a backend could believe: the headers of the
// sources, except the one that gave the client IP, which is reduced to that address, and the forwarded headers, except the ones that the source keeps.
// The basic forwarded headers are then calculated from the connection, as Traefik does on an entrypoint that trusts
// nobody. That makes forwardedHeaders.insecure safe.
func (p *Plugin) cleanHeaders(req *http.Request, result decision) {
	// Traefik only writes these two with addXForwardedSchemeHeaders, so they are corrected instead of added.
	_, hasForwardedScheme := req.Header["X-Forwarded-Scheme"]
	_, hasScheme := req.Header["X-Scheme"]

	used := http.CanonicalHeaderKey(result.header)
	for name := range req.Header {
		plain := plainName(name)
		switch {
		case forwardedHeaders[plain]:
			if name != plain || !result.keep[plain] {
				delete(req.Header, name)
			}
		case p.ownHeaders[plain]:
			if name != used {
				delete(req.Header, name)
			}
		case plain == "X-Forwarded-Server" && name != plain:
			delete(req.Header, name)
		}
	}

	// A proxy may add its value to the one that the visitor sent.
	if _, ok := req.Header[used]; ok && !forwardedHeaders[used] {
		req.Header.Set(used, result.clientIP)
	}

	// What is still there was kept on purpose.
	setMissing(req.Header, "X-Forwarded-Proto", forwardedProto(req))
	proto := req.Header.Get("X-Forwarded-Proto")
	setMissing(req.Header, "X-Forwarded-Port", forwardedPort(req, proto))
	setMissing(req.Header, "X-Forwarded-Host", req.Host)
	if hasForwardedScheme {
		setMissing(req.Header, "X-Forwarded-Scheme", proto)
	}
	if hasScheme {
		setMissing(req.Header, "X-Scheme", proto)
	}
	req.Header.Set("X-Real-Ip", result.clientIP)

	// Traefik adds req.RemoteAddr to X-Forwarded-For when it calls the backend. The client is only missing there when
	// req.RemoteAddr is still the proxy.
	if !p.rewriteRemote && result.clientIP != result.peer {
		setMissing(req.Header, "X-Forwarded-For", result.clientIP)
	}
}

// setMissing writes a header that is not there. An empty value writes nothing.
func setMissing(headers http.Header, name, value string) {
	if value != "" && headers.Get(name) == "" {
		headers.Set(name, value)
	}
}

// forwardedProto returns the protocol of the connection, with the names that Traefik uses for WebSocket.
func forwardedProto(req *http.Request) string {
	webSocket := hasToken(req.Header.Get("Connection"), "upgrade") && hasToken(req.Header.Get("Upgrade"), "websocket")
	switch {
	case webSocket && req.TLS != nil:
		return "wss"
	case webSocket:
		return "ws"
	case req.TLS != nil:
		return "https"
	default:
		return "http"
	}
}

// forwardedPort returns the port that the client asked for with proto.
func forwardedPort(req *http.Request, proto string) string {
	if _, port, err := net.SplitHostPort(req.Host); err == nil && port != "" {
		return port
	}
	if req.TLS != nil || proto == "https" || proto == "wss" {
		return "443"
	}
	return "80"
}

// hasToken reports whether a comma-separated header value contains token.
func hasToken(value, token string) bool {
	for _, part := range strings.Split(value, ",") {
		if strings.EqualFold(strings.TrimSpace(part), token) {
			return true
		}
	}
	return false
}
