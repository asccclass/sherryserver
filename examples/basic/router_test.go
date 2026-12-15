package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	router := NewRouter(nil, "www/html")
	for _, tc := range []struct{ path, body string }{
		{"/", "SherryServer 標準範例"},
		{"/healthz", "ok\n"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest("GET", tc.path, nil))
			if response.Code != 200 || !strings.Contains(response.Body.String(), tc.body) {
				t.Fatalf("GET %s: status=%d body=%q", tc.path, response.Code, response.Body.String())
			}
		})
	}
}
