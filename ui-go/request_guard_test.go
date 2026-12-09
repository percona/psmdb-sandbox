package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSameOriginOnly(t *testing.T) {
	handler := sameOriginOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	cases := []struct {
		name    string
		method  string
		headers map[string]string
		body    string
		want    int
	}{
		{"same-origin JSON", http.MethodPost, map[string]string{"Origin": "http://127.0.0.1:5001", "Sec-Fetch-Site": "same-origin", "Content-Type": "application/json"}, `{}`, http.StatusNoContent},
		{"JSON with charset", http.MethodPost, map[string]string{"Content-Type": "application/json; charset=utf-8"}, `{}`, http.StatusNoContent},
		{"multipart upload", http.MethodPost, map[string]string{"Origin": "http://127.0.0.1:5001", "Content-Type": "multipart/form-data; boundary=x"}, "--x--", http.StatusNoContent},
		{"bodyless POST", http.MethodPost, map[string]string{"Sec-Fetch-Site": "same-origin"}, "", http.StatusNoContent},
		{"CLI client without browser headers", http.MethodDelete, nil, "", http.StatusNoContent},
		{"cross-site GET is allowed", http.MethodGet, map[string]string{"Origin": "http://evil.example", "Sec-Fetch-Site": "cross-site"}, "", http.StatusNoContent},
		{"foreign port", http.MethodPost, map[string]string{"Origin": "http://127.0.0.1:8080", "Content-Type": "application/json"}, `{}`, http.StatusForbidden},
		{"foreign Origin", http.MethodPost, map[string]string{"Origin": "http://evil.example", "Content-Type": "application/json"}, `{}`, http.StatusForbidden},
		{"null Origin", http.MethodPost, map[string]string{"Origin": "null", "Content-Type": "application/json"}, `{}`, http.StatusForbidden},
		{"cross-site fetch metadata", http.MethodPost, map[string]string{"Sec-Fetch-Site": "cross-site", "Content-Type": "application/json"}, `{}`, http.StatusForbidden},
		{"same-site fetch metadata", http.MethodDelete, map[string]string{"Sec-Fetch-Site": "same-site"}, "", http.StatusForbidden},
		{"text/plain body", http.MethodPost, map[string]string{"Content-Type": "text/plain"}, `{}`, http.StatusUnsupportedMediaType},
		{"form-encoded body", http.MethodPost, map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, "a=b", http.StatusUnsupportedMediaType},
		{"body without Content-Type", http.MethodPost, nil, `{}`, http.StatusUnsupportedMediaType},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "http://127.0.0.1:5001/api/environment", strings.NewReader(tc.body))
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestSameHost(t *testing.T) {
	cases := []struct {
		origin, host string
		want         bool
	}{
		{"http://127.0.0.1:5001", "127.0.0.1:5001", true},
		{"https://sandbox.example", "sandbox.example:443", true},
		{"http://sandbox.example", "sandbox.example:80", true},
		{"https://Sandbox.Example", "sandbox.example", true},
		{"http://[::1]:5001", "[::1]:5001", true},
		{"https://sandbox.example", "sandbox.example:80", false},
		{"http://127.0.0.1:5001", "127.0.0.1:5002", false},
		{"http://evil.example", "sandbox.example", false},
		{"null", "sandbox.example", false},
	}
	for _, tc := range cases {
		if got := sameHost(tc.origin, tc.host); got != tc.want {
			t.Errorf("sameHost(%q, %q) = %v, want %v", tc.origin, tc.host, got, tc.want)
		}
	}
}
