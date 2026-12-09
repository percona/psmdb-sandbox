package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testAuthToken = "0123456789abcdef-token"

func TestAuthTokenForHost(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "localhost", "[::1]", "::1", "127.0.0.2"} {
		if token, err := authTokenForHost(host, ""); err != nil || token != "" {
			t.Errorf("%s without token: %q, %v", host, token, err)
		}
	}
	for _, host := range []string{"0.0.0.0", "::", "10.0.0.5", "sandbox.example"} {
		if _, err := authTokenForHost(host, ""); err == nil || !strings.Contains(err.Error(), "UI_AUTH_TOKEN") {
			t.Errorf("%s without token accepted: %v", host, err)
		}
		if token, err := authTokenForHost(host, " "+testAuthToken+" "); err != nil || token != testAuthToken {
			t.Errorf("%s with token: %q, %v", host, token, err)
		}
	}
	if _, err := authTokenForHost("0.0.0.0", "short"); err == nil {
		t.Error("short token accepted")
	}
	for _, token := range []string{"0123456789abcdef;extra", "0123456789abcdef extra", "0123456789abcdef+extra", `0123456789abcdef"extra`} {
		if _, err := authTokenForHost("0.0.0.0", token); err == nil {
			t.Errorf("token %q that cannot round-trip through the login URL and cookie accepted", token)
		}
	}
	if token, _ := authTokenForHost("127.0.0.1", testAuthToken); token != testAuthToken {
		t.Error("token on a loopback bind was ignored")
	}
}

func TestRequireToken(t *testing.T) {
	handler := requireToken(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), testAuthToken)
	serve := func(req *http.Request) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	cases := []struct {
		name   string
		method string
		path   string
		header map[string]string
		cookie string
		want   int
	}{
		{"no credentials on API", http.MethodPost, "/api/environment", nil, "", http.StatusUnauthorized},
		{"no credentials on page", http.MethodGet, "/", nil, "", http.StatusUnauthorized},
		{"no credentials on static asset", http.MethodGet, "/static/app.js", nil, "", http.StatusUnauthorized},
		{"no credentials on job stream", http.MethodGet, "/api/job/x/stream", nil, "", http.StatusUnauthorized},
		{"bearer token", http.MethodPost, "/api/environment", map[string]string{"Authorization": "Bearer " + testAuthToken}, "", http.StatusNoContent},
		{"wrong bearer token", http.MethodPost, "/api/environment", map[string]string{"Authorization": "Bearer nope"}, "", http.StatusUnauthorized},
		{"bearer prefix only", http.MethodPost, "/api/environment", map[string]string{"Authorization": "Bearer " + testAuthToken[:8]}, "", http.StatusUnauthorized},
		{"cookie", http.MethodGet, "/api/job/x/stream", nil, testAuthToken, http.StatusNoContent},
		{"wrong cookie", http.MethodGet, "/", nil, "nope", http.StatusUnauthorized},
		{"wrong login token", http.MethodGet, "/?token=nope", nil, "", http.StatusUnauthorized},
		{"login token on POST is ignored", http.MethodPost, "/api/environment?token=" + testAuthToken, nil, "", http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			for k, v := range tc.header {
				req.Header.Set(k, v)
			}
			if tc.cookie != "" {
				req.AddCookie(&http.Cookie{Name: authCookieName, Value: tc.cookie})
			}
			if rec := serve(req); rec.Code != tc.want {
				t.Fatalf("got %d, want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}

	rec := serve(httptest.NewRequest(http.MethodPost, "/api/environment", nil))
	if !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
		t.Errorf("API 401 is not JSON: %q", rec.Header().Get("Content-Type"))
	}

	rec = serve(httptest.NewRequest(http.MethodGet, "/environment/e1?token="+testAuthToken+"&tab=hosts", nil))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/environment/e1?tab=hosts" {
		t.Fatalf("login redirect = %d %q", rec.Code, rec.Header().Get("Location"))
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != authCookieName || cookies[0].Value != testAuthToken ||
		!cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].Secure {
		t.Fatalf("unexpected login cookie: %#v", cookies)
	}

	req := httptest.NewRequest(http.MethodGet, "/?token="+testAuthToken, nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	if cookies := serve(req).Result().Cookies(); len(cookies) != 1 || !cookies[0].Secure {
		t.Fatalf("cookie behind an HTTPS proxy is not Secure: %#v", cookies)
	}
}
