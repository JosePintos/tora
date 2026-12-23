// Package origin decides whether a request came through CloudFront and which IP
// address the visitor has.
//
// API Gateway has a public address of its own, so anyone who finds it could
// skip CloudFront and send any header they like. CloudFront adds a secret to
// every request it forwards. Only when that secret matches are the request, and
// the visitor address CloudFront wrote into it, trusted.
package origin

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"net/netip"
)

const (
	// SecretHeader carries the secret that CloudFront adds to each request.
	SecretHeader = "X-Origin-Secret" //nolint:gosec // G101 false positive: a header name, not a credential
	// ViewerIPHeader carries the visitor's IP address. A CloudFront Function
	// overwrites whatever value the visitor sent.
	ViewerIPHeader = "X-Viewer-IP"
)

// ipv6PrefixBits is how much of an IPv6 address identifies a visitor. Networks
// hand each customer at least a /64, so one person can use any of its 2^64
// addresses. Counting full addresses would let them dodge a limit per address.
const ipv6PrefixBits = 64

type contextKey struct{}

// ClientIPFromContext returns the visitor's IP address, or for IPv6 the start
// of their /64 network. ok is false when Middleware didn't run or, locally,
// when the connection's address couldn't be read.
func ClientIPFromContext(ctx context.Context) (ip string, ok bool) {
	ip, ok = ctx.Value(contextKey{}).(string)
	return ip, ok
}

// Middleware puts the visitor's IP address in the request context.
//
// With a secret, a request without the right SecretHeader or without a valid
// ViewerIPHeader is refused with HTTP 403. Without one (local development)
// every request passes, both headers are ignored, and the address is that of
// the connection.
func Middleware(secret string, next http.Handler) http.Handler {
	// Comparing hashes makes both sides the same length. ConstantTimeCompare
	// returns early on different lengths, which would reveal the secret's.
	want := sha256.Sum256([]byte(secret))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if secret == "" {
			if peer, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
				r = withClientIP(r, peer.Addr())
			}
			next.ServeHTTP(w, r)
			return
		}

		got := sha256.Sum256([]byte(r.Header.Get(SecretHeader)))
		if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		viewer, err := netip.ParseAddr(r.Header.Get(ViewerIPHeader))
		if err != nil {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, withClientIP(r, viewer))
	})
}

func withClientIP(r *http.Request, addr netip.Addr) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), contextKey{}, normalize(addr)))
}

// normalize returns one text form per visitor: an IPv4 address written as IPv6
// (::ffff:1.2.3.4) becomes IPv4, and an IPv6 address is cut to its network.
func normalize(addr netip.Addr) string {
	addr = addr.Unmap().WithZone("")
	if addr.Is4() {
		return addr.String()
	}
	return netip.PrefixFrom(addr, ipv6PrefixBits).Masked().Addr().String()
}
