package runtime

import (
	"context"
	"errors"
	"fmt"
	"net"
	neturl "net/url"
	"strings"
	"syscall"
)

// Request errors must not include credentials, query parameters, request
// bodies, headers, or arbitrary host error strings which may repeat them.
func requestDisplayURL(raw string) string {
	u, err := neturl.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "<invalid or unsupported URL>"
	}
	hasQuery := u.RawQuery != "" || u.ForceQuery
	u.User = nil
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	result := u.String()
	if hasQuery {
		result += "?[redacted]"
	}
	return result
}

func requestDisplayMethod(method string) string {
	if len(method) == 0 || len(method) > 64 {
		return "<invalid method>"
	}
	for _, r := range method {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || strings.ContainsRune("!#$%&'*+-.^_`|~", r)) {
			return "<invalid method>"
		}
	}
	return method
}

func requestFailure(method, rawURL, phase, cause, hint string) ObjectValue {
	location := requestDisplayURL(rawURL)
	method = requestDisplayMethod(method)
	message := fmt.Sprintf("req() %s %s: %s (%s). %s", method, location, cause, phase, hint)
	return ObjectValue{
		"type": AtomValue("error"), "kind": AtomValue("network"),
		"operation": MakeString("req"), "phase": AtomValue(phase),
		"method": MakeString(method), "url": MakeString(location),
		"cause": MakeString(cause), "hint": MakeString(hint), "error": MakeString(message),
	}
}

func requestTransportCause(err error) (string, string) {
	var urlErr *neturl.Error
	if errors.As(err, &urlErr) && urlErr.Err != nil {
		err = urlErr.Err
	}
	var dns *net.DNSError
	var netErr net.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "request timed out", "Check the server and network timeout."
	case errors.As(err, &dns):
		return "DNS lookup failed", "Check the hostname and DNS configuration."
	case errors.Is(err, syscall.ECONNREFUSED):
		return "connection refused", "Check that the server is listening and reachable."
	case errors.As(err, &netErr) && netErr.Timeout():
		return "request timed out", "Check the server and network timeout."
	case strings.Contains(strings.ToLower(err.Error()), "certificate"):
		return "TLS certificate validation failed", "Check the server certificate and system trust store."
	default:
		return "network request failed", "Check the network, server and TLS configuration."
	}
}
