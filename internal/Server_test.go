package internal

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sapiderman/seed-go/internal/handlers"
	"github.com/sapiderman/seed-go/internal/router"
)

func TestAll(t *testing.T) {

	r := router.NewRouter()
	r.Router = http.NewServeMux()

	h := handlers.NewHealth()
	r.Router.HandleFunc("/health", h.Handler)
	r.Router.HandleFunc("GET /v1/hello", handlers.Hello)
	r.Router.HandleFunc("GET /v1/time", handlers.GetTime)

	HealthCheckTesting(t, r)
	NoRouteTesting(t, r)
	HelloHandlerTesting(t, r)
	TimeHandlerTesting(t, r)
}

func HealthCheckTesting(t *testing.T, r *router.Router) {
	t.Log("Testing HealthCheck")
	recorder := httptest.NewRecorder()
	healthRequest := httptest.NewRequest("GET", "/health", nil)
	r.Router.ServeHTTP(recorder, healthRequest)
	if recorder.Code != http.StatusOK {
		t.Errorf("expecting healthcheck status 200 but %d", recorder.Code)
		t.FailNow()
	}
}

func NoRouteTesting(t *testing.T, r *router.Router) {

	t.Log("Testing nonexistent route")
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/nonexistent", nil)
	r.Router.ServeHTTP(recorder, request)
	if recorder.Code == http.StatusOK {
		t.Errorf("expecting http status 404 but got %d", recorder.Code)
		t.FailNow()
	}
}

func HelloHandlerTesting(t *testing.T, r *router.Router) {

	t.Log("Testing /v1/hello")
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/v1/hello", nil)
	r.Router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Errorf("expecting status 200 but got %d", recorder.Code)
		t.FailNow()
	}

}

func TimeHandlerTesting(t *testing.T, r *router.Router) {

	t.Log("Testing /v1/time")
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/v1/time", nil)
	r.Router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Errorf("expecting status 200 but got %d", recorder.Code)
		t.FailNow()
	}

}
