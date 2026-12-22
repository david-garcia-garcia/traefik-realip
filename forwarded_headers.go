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

// resetForwardedHeaders leaves the forwarded headers of a direct request as Traefik does on an entrypoint that trusts
// nobody: the ones that arrived are deleted, and the basic ones are calculated from the connection. It makes
// forwardedHeaders.insecure safe for direct traffic. X-Forwarded-For stays empty because Traefik adds
// req.RemoteAddr to it when it calls the backend.
func resetForwardedHeaders(req *http.Request, clientIP string) {
	// Traefik only writes these two with addXForwardedSchemeHeaders, so they are corrected instead of added.
	_, hasForwardedScheme := req.Header["X-Forwarded-Scheme"]
	_, hasScheme := req.Header["X-Scheme"]

	for name := range req.Header {
		// Go keeps X_Forwarded_Proto as a different header, but many backends read both as the same one.
		canonical := http.CanonicalHeaderKey(strings.ReplaceAll(name, "_", "-"))
		if forwardedHeaders[canonical] || canonical != name && canonical == "X-Forwarded-Server" {
			delete(req.Header, name)
		}
	}

	proto := forwardedProto(req)
	req.Header.Set("X-Real-Ip", clientIP)
	req.Header.Set("X-Forwarded-Proto", proto)
	req.Header.Set("X-Forwarded-Port", forwardedPort(req))
	if req.Host != "" {
		req.Header.Set("X-Forwarded-Host", req.Host)
	}
	if hasForwardedScheme {
		req.Header.Set("X-Forwarded-Scheme", proto)
	}
	if hasScheme {
		req.Header.Set("X-Scheme", proto)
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

// forwardedPort returns the port that the client asked for.
func forwardedPort(req *http.Request) string {
	if _, port, err := net.SplitHostPort(req.Host); err == nil && port != "" {
		return port
	}
	if req.TLS != nil {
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
