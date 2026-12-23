package origin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const secret = "0123456789abcdef0123456789abcdef"

// serve sends one request through the middleware. reached reports whether the
// next handler ran, and ip is the address it found in the context.
func serve(configured, remoteAddr string, headers map[string]string) (status int, reached bool, ip string) {
	handler := Middleware(configured, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		reached = true
		ip, _ = ClientIPFromContext(r.Context())
	}))

	req := httptest.NewRequest(http.MethodPost, "/query", nil)
	req.RemoteAddr = remoteAddr
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Code, reached, ip
}

func TestMiddleware_RefusesRequestsThatSkipCloudFront(t *testing.T) {
	for name, headers := range map[string]map[string]string{
		"no headers":       {},
		"no secret":        {ViewerIPHeader: "203.0.113.7"},
		"wrong secret":     {SecretHeader: "x" + secret[1:], ViewerIPHeader: "203.0.113.7"},
		"start of secret":  {SecretHeader: secret[:10], ViewerIPHeader: "203.0.113.7"},
		"no address":       {SecretHeader: secret},
		"invalid address":  {SecretHeader: secret, ViewerIPHeader: "not-an-ip"},
		"address list":     {SecretHeader: secret, ViewerIPHeader: "203.0.113.7, 198.51.100.1"},
		"address and port": {SecretHeader: secret, ViewerIPHeader: "203.0.113.7:443"},
	} {
		t.Run(name, func(t *testing.T) {
			status, reached, _ := serve(secret, "127.0.0.1:5000", headers)
			if status != http.StatusForbidden || reached {
				t.Errorf("status = %d, reached the API = %v, want 403 and false", status, reached)
			}
		})
	}
}

func TestMiddleware_ReadsTheViewerAddress(t *testing.T) {
	for viewer, want := range map[string]string{
		"203.0.113.7":          "203.0.113.7",
		"::ffff:203.0.113.7":   "203.0.113.7",
		"2001:db8:1:2:3:4:5:6": "2001:db8:1:2::",
		"2001:db8:1:2:ffff::1": "2001:db8:1:2::",
		"2001:db8:1:3::1":      "2001:db8:1:3::",
	} {
		t.Run(viewer, func(t *testing.T) {
			status, reached, ip := serve(secret, "127.0.0.1:5000", map[string]string{
				SecretHeader: secret, ViewerIPHeader: viewer,
			})
			if status != http.StatusOK || !reached || ip != want {
				t.Errorf("status = %d, reached = %v, ip = %q, want 200, true and %q", status, reached, ip, want)
			}
		})
	}
}

func TestMiddleware_WithoutASecretUsesTheConnection(t *testing.T) {
	for remote, want := range map[string]string{
		"192.0.2.4:5000":            "192.0.2.4",
		"[2001:db8:1:2:3::4]:5000":  "2001:db8:1:2::",
		"[fe80::1%25eth0]:5000":     "fe80::",
		"not an address, no reason": "",
	} {
		t.Run(remote, func(t *testing.T) {
			// The header is ignored: nothing proves who wrote it.
			status, reached, ip := serve("", remote, map[string]string{ViewerIPHeader: "203.0.113.7"})
			if status != http.StatusOK || !reached || ip != want {
				t.Errorf("status = %d, reached = %v, ip = %q, want 200, true and %q", status, reached, ip, want)
			}
		})
	}
}
