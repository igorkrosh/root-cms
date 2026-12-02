package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"root-cms/internal/shared/httpx"
)

type contextKey int

const (
	clientIPKey contextKey = iota
	userAgentKey
	tokenKey
	sessionKey
)

// Middleware attaches the client IP, the raw session token and, when the cookie
// is valid, the session to the request context. It never rejects a request:
// handlers decide. Storage failures answer 500 instead of looking like a
// missing session.
func (s *Service) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := context.WithValue(c.Request.Context(), clientIPKey, c.ClientIP())
		ctx = context.WithValue(ctx, userAgentKey, c.Request.UserAgent())

		if raw, err := c.Cookie(CookieName); err == nil && raw != "" {
			ctx = context.WithValue(ctx, tokenKey, raw)

			session, err := s.Authenticate(ctx, raw)
			switch {
			case err == nil:
				ctx = context.WithValue(ctx, sessionKey, session)
				ctx = httpx.WithPrincipal(ctx, httpx.Principal{
					UserID:      session.User.ID,
					Permissions: session.Permissions,
				})
			case errors.Is(err, ErrUnauthorized):
			default:
				c.AbortWithStatusJSON(
					http.StatusInternalServerError,
					gin.H{"code": "internal", "message": "session lookup failed"},
				)
				return
			}
		}

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// ClientIP returns the address recorded by Middleware.
func ClientIP(ctx context.Context) string {
	ip, _ := ctx.Value(clientIPKey).(string)
	return ip
}

// UserAgent returns the user agent recorded by Middleware.
func UserAgent(ctx context.Context) string {
	agent, _ := ctx.Value(userAgentKey).(string)
	return agent
}

// Token returns the raw cookie value recorded by Middleware.
func Token(ctx context.Context) string {
	token, _ := ctx.Value(tokenKey).(string)
	return token
}

// SessionFromContext returns the session stored by Middleware.
func SessionFromContext(ctx context.Context) (Session, bool) {
	session, ok := ctx.Value(sessionKey).(Session)
	return session, ok
}
