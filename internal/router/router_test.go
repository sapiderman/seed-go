package router_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sapiderman/seed-go/internal/handlers"
	"github.com/sapiderman/seed-go/internal/router"
)

func TestInitRoutes(t *testing.T) {
	r := router.NewRouter()
	r.Router = http.NewServeMux()
	r.Handlers = handlers.NewHandlers(nil)
	router.InitRoutes(r)

	cases := []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/", "", http.StatusOK},
		{"GET", "/health", "", http.StatusOK},
		{"GET", "/v1/hello", "", http.StatusOK},
		{"POST", "/v1/hello", "", http.StatusMethodNotAllowed},
		{"POST", "/v1/callback/kredini", "{", http.StatusBadRequest},
		{"GET", "/docs/", "", http.StatusOK},
		{"GET", "/web/", "", http.StatusOK},
		{"GET", "/web/static/css/bootstrap.min.css", "", http.StatusOK},
		{"GET", "/web/missing.html", "", http.StatusNotFound},
		{"GET", "/nonexistent", "", http.StatusNotFound},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		rr := httptest.NewRecorder()
		r.Router.ServeHTTP(rr, req)
		if rr.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, rr.Code, tc.want)
		}
	}
}
