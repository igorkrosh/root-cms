package auth

import (
	"net/http"
	"time"
)

// CookieName is the httpOnly session cookie of the admin panel.
const CookieName = "cms_session"

// Cookie renders the session cookie for Set-Cookie.
func Cookie(raw string, ttl time.Duration) string {
	return (&http.Cookie{
		Name:     CookieName,
		Value:    raw,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(ttl.Seconds()),
	}).String()
}

// ClearCookie renders a cookie that removes the session from the browser.
func ClearCookie() string {
	return (&http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
	}).String()
}
