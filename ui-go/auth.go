package main

import (
	"crypto/subtle"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strings"
)

const (
	authCookieName     = "psmdb_sandbox_token"
	minAuthTokenLength = 16
)

// authTokenRe keeps the token unchanged in the login URL query, the cookie and the Authorization header.
var authTokenRe = regexp.MustCompile(`^[A-Za-z0-9_.~-]+$`)

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

// authTokenForHost returns the configured token, refusing a network bind without one.
func authTokenForHost(host, token string) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		if !isLoopbackHost(host) {
			return "", fmt.Errorf("UI_HOST=%s makes the UI reachable from the network; set UI_AUTH_TOKEN to a random string of at least %d characters", host, minAuthTokenLength)
		}
		return "", nil
	}
	if len(token) < minAuthTokenLength {
		return "", fmt.Errorf("UI_AUTH_TOKEN must be at least %d characters", minAuthTokenLength)
	}
	if !authTokenRe.MatchString(token) {
		return "", fmt.Errorf("UI_AUTH_TOKEN may contain only letters, digits and the characters _ . ~ -")
	}
	return token, nil
}

// requireToken accepts a bearer token, or a cookie set by opening any page with ?token=, since EventSource cannot send headers.
func requireToken(next http.Handler, token string) http.Handler {
	matches := func(candidate string) bool {
		return subtle.ConstantTimeCompare([]byte(candidate), []byte(token)) == 1
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if login := r.URL.Query().Get("token"); login != "" && r.Method == http.MethodGet {
			if !matches(login) {
				unauthorized(w, r)
				return
			}
			http.SetCookie(w, &http.Cookie{
				Name:     authCookieName,
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteStrictMode,
				Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
			})
			target := *r.URL
			query := target.Query()
			query.Del("token")
			target.RawQuery = query.Encode()
			http.Redirect(w, r, target.RequestURI(), http.StatusSeeOther)
			return
		}
		if bearer, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && matches(bearer) {
			next.ServeHTTP(w, r)
			return
		}
		if cookie, err := r.Cookie(authCookieName); err == nil && matches(cookie.Value) {
			next.ServeHTTP(w, r)
			return
		}
		unauthorized(w, r)
	})
}

func unauthorized(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		jsonError(w, http.StatusUnauthorized, "authentication required: send Authorization: Bearer <UI_AUTH_TOKEN>")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	fmt.Fprintln(w, "Authentication required. Open /?token=<UI_AUTH_TOKEN> on this server to sign in.")
}
