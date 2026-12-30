package signin

import (
	"net/netip"
	"os"
	"strings"

	"go.laravel.com/web"
)

// Network is the visitor's address for limits: an IPv4 address or an IPv6 /64.
// Some hosts put a proxy whose address keeps changing after the visitor in X-Forwarded-For, so the framework reports the
// proxy. VISITOR_IP_HEADER names a header that the host always overwrites. Never set it where visitors can send their own.
func Network(r *web.Request) string {
	header := os.Getenv("VISITOR_IP_HEADER")
	if header == "" {
		return r.IPNetwork()
	}
	address, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get(header)))
	if err != nil {
		return r.IPNetwork()
	}
	address = address.Unmap().WithZone("")
	if address.Is4() {
		return address.String()
	}
	return netip.PrefixFrom(address, 64).Masked().String()
}
