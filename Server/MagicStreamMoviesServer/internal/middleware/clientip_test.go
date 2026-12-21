package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name, header string
		hops         int
		want         string
	}{
		{"no proxies: header ignored", "6.6.6.6", 0, "10.0.0.1"},
		{"one proxy", "1.1.1.1", 1, "1.1.1.1"},
		{"visitor behind Vercel and Render", "1.1.1.1, 76.76.21.21", 2, "1.1.1.1"},
		{"forged entry at the front is skipped", "6.6.6.6, 1.1.1.1, 76.76.21.21", 2, "1.1.1.1"},
		{"fewer entries than hops", "1.1.1.1", 2, "1.1.1.1"},
		{"missing header", "", 2, "10.0.0.1"},
		{"not an address", "garbage", 1, "10.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			req.RemoteAddr = "10.0.0.1:4000"
			req.Header.Set("X-Forwarded-For", tt.header)
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = req
			if got := ClientIP(c, tt.hops); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
