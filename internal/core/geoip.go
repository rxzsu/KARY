package core

import (
	"net"
	"net/netip"
	"strings"
	"sync"

	"github.com/nsvl/kary/internal/assets"
	"github.com/oschwald/geoip2-golang/v2"
)

var (
	geoOnce  sync.Once
	geoDB    *geoip2.Reader
	geoCache sync.Map
)

func initGeoDB() {
	data, err := assets.GeoIPBytes()
	if err != nil {
		return
	}
	db, err := geoip2.OpenBytes(data)
	if err != nil {
		return
	}
	geoDB = db
}

// LookupCountry resolves host (IP or domain) and returns its 2-letter ISO country code.
func LookupCountry(host string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	if cached, ok := geoCache.Load(host); ok {
		return cached.(string)
	}

	geoOnce.Do(initGeoDB)
	if geoDB == nil {
		return ""
	}

	var addr netip.Addr
	if parsed, err := netip.ParseAddr(host); err == nil {
		addr = parsed
	} else if ips, err := net.LookupIP(host); err == nil {
		for _, ip := range ips {
			if a, ok := netip.AddrFromSlice(ip); ok {
				addr = a.Unmap()
				break
			}
		}
	}

	code := ""
	if addr.IsValid() {
		if rec, err := geoDB.Country(addr); err == nil && rec.HasData() {
			code = rec.Country.ISOCode
		}
	}
	geoCache.Store(host, code)
	return code
}
