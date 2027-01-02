package runtime

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
)

func reqText(t *testing.T, o ObjectValue, key string) string {
	t.Helper()
	value, ok := o[key].(*StringValue)
	if !ok {
		t.Fatalf("field %s: got %T", key, o[key])
	}
	return value.stringContent()
}
func TestRequestDiagnostics(t *testing.T) {
	o := requestFailure("GET", "https://user:password@example.test/path?token=secret#fragment", "send", "connection refused", "Check the server.")
	if got := reqText(t, o, "url"); got != "https://example.test/path?[redacted]" {
		t.Fatal(got)
	}
	for _, key := range []string{"error", "url", "cause", "hint"} {
		text := reqText(t, o, key)
		for _, secret := range []string{"user", "password", "token", "secret", "fragment"} {
			if strings.Contains(text, secret) {
				t.Fatalf("%s leaked %q in %q", key, secret, text)
			}
		}
	}
	if got := requestDisplayURL("http://secret:pass@bad host/?x=secret"); got != "<invalid or unsupported URL>" {
		t.Fatal(got)
	}
	if got := requestDisplayMethod("BAD secret\n"); got != "<invalid method>" {
		t.Fatal(got)
	}
	if cause, _ := requestTransportCause(fmt.Errorf("dial: %w", syscall.ECONNREFUSED)); cause != "connection refused" {
		t.Fatal(cause)
	}
	if cause, _ := requestTransportCause(&net.DNSError{Err: "no such host", Name: "secret"}); cause != "DNS lookup failed" {
		t.Fatal(cause)
	}
	if cause, _ := requestTransportCause(errors.New("private-token certificate")); cause != "TLS certificate validation failed" {
		t.Fatal(cause)
	}
}
func TestRequestHTTPResponseAndReadError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/target", http.StatusFound)
		case "/truncated":
			conn, buf, err := w.(http.Hijacker).Hijack()
			if err != nil {
				return
			}
			fmt.Fprint(buf, "HTTP/1.1 200 OK\r\nContent-Length: 10\r\n\r\nx")
			buf.Flush()
			conn.Close()
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, "missing")
		}
	}))
	defer server.Close()
	request := func(path string) ObjectValue {
		v, err := (&Context{}).oakReq([]Value{ObjectValue{"url": MakeString(server.URL + path)}})
		if err != nil {
			t.Fatal(err)
		}
		return v.(ObjectValue)
	}
	if got := request("/redirect"); got["type"] != AtomValue("resp") || got["resp"].(ObjectValue)["status"] != IntValue(302) {
		t.Fatal(got)
	}
	if got := request("/missing"); got["type"] != AtomValue("resp") || got["resp"].(ObjectValue)["status"] != IntValue(404) {
		t.Fatal(got)
	}
	if got := request("/truncated?secret=token"); got["type"] != AtomValue("error") || got["phase"] != AtomValue("read") || strings.Contains(reqText(t, got, "error"), "token") {
		t.Fatal(got)
	}
}
