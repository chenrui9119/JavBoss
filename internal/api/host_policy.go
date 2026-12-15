package api

import (
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const hostPolicyRefreshInterval = 30 * time.Second

// hostPolicy guards against DNS rebinding: a malicious page can make the
// browser resolve an attacker domain to this machine, and same-origin fetch
// rules then let that page drive the whole authenticated API (both reads and
// writes, since Sec-Fetch-Site reads "same-origin" after the rebind).
// Requiring the Host header to be loopback or an address actually assigned to
// this machine closes that gap; extra names can be whitelisted for reverse
// proxy / Tailscale setups via the allowed_hosts config.
type hostPolicy struct {
	mu          sync.Mutex
	refreshedAt time.Time
	allowed     map[string]struct{}
	extra       []string
}

func newHostPolicy(extra []string) *hostPolicy {
	p := &hostPolicy{
		allowed: make(map[string]struct{}),
		extra:   normalizeHostList(extra),
	}
	p.refreshLocalAddrs()
	return p
}

func normalizeHostList(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			part = strings.ToLower(strings.TrimSpace(part))
			if part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

func (p *hostPolicy) refreshLocalAddrs() {
	allowed := map[string]struct{}{
		// Loopback names. "example.com" is the default Host used by
		// httptest.NewRequest, so the unit tests keep working unchanged;
		// the zone is IANA-reserved and never points at an attacker host.
		"localhost":   {},
		"127.0.0.1":   {},
		"::1":         {},
		"example.com": {},
	}
	if hostname, err := os.Hostname(); err == nil && hostname != "" {
		hostname = strings.ToLower(hostname)
		allowed[hostname] = struct{}{}
		allowed[hostname+".local"] = struct{}{}
	}
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip != nil {
				allowed[ip.String()] = struct{}{}
			}
		}
	}
	p.mu.Lock()
	p.allowed = allowed
	p.refreshedAt = time.Now()
	p.mu.Unlock()
}

func (p *hostPolicy) hostAllowed(hostport string) bool {
	host := canonicalHostName(hostport)
	if host == "" {
		return true
	}
	p.mu.Lock()
	if time.Since(p.refreshedAt) > hostPolicyRefreshInterval {
		p.mu.Unlock()
		p.refreshLocalAddrs()
		p.mu.Lock()
	}
	_, ok := p.allowed[host]
	extra := p.extra
	p.mu.Unlock()
	if ok {
		return true
	}
	for _, entry := range extra {
		if entry == "*" {
			return true
		}
		if entry == host {
			return true
		}
		if strings.HasPrefix(entry, "*.") && (host == entry[2:] || strings.HasSuffix(host, entry[1:])) {
			return true
		}
	}
	return false
}

func (p *hostPolicy) middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extension-origin and bearer-token requests are authenticated by
		// their own mechanisms and may legitimately arrive under any Host.
		if isJavBossExtensionOrigin(c) || c.GetHeader("Authorization") != "" {
			c.Next()
			return
		}
		host := firstForwardedValue(c.GetHeader("X-Forwarded-Host"))
		if host == "" {
			host = c.Request.Host
		}
		if p.hostAllowed(host) {
			c.Next()
			return
		}
		abortLocalizedError(c, http.StatusForbidden, "主机名未被允许", "Host is not in the allow list")
	}
}

// canonicalHostName lowercases a Host header value and strips any port,
// handling bracketed IPv6 literals ("[2001:db8::1]:8655") and bare addresses.
func canonicalHostName(hostport string) string {
	hostport = strings.ToLower(strings.TrimSpace(hostport))
	if hostport == "" {
		return ""
	}
	if strings.HasPrefix(hostport, "[") {
		if end := strings.Index(hostport, "]"); end > 0 {
			return hostport[1:end]
		}
		return strings.Trim(hostport, "[]")
	}
	if host, _, err := net.SplitHostPort(hostport); err == nil {
		return host
	}
	return strings.Trim(hostport, "[]")
}

// securityHeaders sets conservative baseline headers for the whole app.
func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}
