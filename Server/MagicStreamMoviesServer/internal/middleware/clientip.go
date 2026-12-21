package middleware

import (
	"net/netip"
	"strings"

	"github.com/gin-gonic/gin"
)

// ClientIP finds the visitor's address when hops trusted proxies sit in front of the server.
// Each appends its peer's address to X-Forwarded-For, so the visitor is hops from the end.
func ClientIP(c *gin.Context, hops int) string {
	if hops > 0 {
		parts := strings.Split(c.GetHeader("X-Forwarded-For"), ",")
		candidate := strings.TrimSpace(parts[max(len(parts)-hops, 0)])
		if addr, err := netip.ParseAddr(candidate); err == nil {
			return addr.String()
		}
	}
	return c.RemoteIP()
}

func ByIP(hops int) func(*gin.Context) string {
	return func(c *gin.Context) string { return ClientIP(c, hops) }
}

// ByUser keys a rate limit on the signed-in user, which can't be faked with headers.
func ByUser(c *gin.Context) string {
	return c.GetString(UserIDKey)
}
