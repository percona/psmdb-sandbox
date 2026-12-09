package main

import (
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// sameOriginOnly blocks cross-site state-changing requests, since the browser sends the auth cookie and loopback binds have no authentication.
func sameOriginOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
			jsonError(w, http.StatusForbidden, "cross-site request rejected")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && !sameHost(origin, r.Host) {
			jsonError(w, http.StatusForbidden, "cross-origin request rejected")
			return
		}
		if r.ContentLength != 0 {
			mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if mediaType != "application/json" && mediaType != "multipart/form-data" {
				jsonError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json or multipart/form-data")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// allowedHostsOnly rejects unknown Host names so DNS rebinding cannot make a foreign site same-origin with the UI.
func allowedHostsOnly(next http.Handler, extraHosts []string) http.Handler {
	allowed := map[string]bool{"localhost": true}
	for _, h := range extraHosts {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
			allowed[h] = true
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "" {
			name := strings.ToLower((&url.URL{Host: r.Host}).Hostname())
			if net.ParseIP(name) == nil && !allowed[name] {
				jsonError(w, http.StatusMisdirectedRequest, "host "+name+" is not allowed; add it to UI_ALLOWED_HOSTS")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// sameHost compares hostnames and ports, since proxies may add the scheme's default port to Host.
func sameHost(origin, host string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || host == "" {
		return false
	}
	defaultPort := map[string]string{"http": "80", "https": "443"}[u.Scheme]
	port := func(p string) string {
		if p == "" {
			return defaultPort
		}
		return p
	}
	h := &url.URL{Host: host}
	return strings.EqualFold(u.Hostname(), h.Hostname()) && port(u.Port()) == port(h.Port())
}
