package router

import (
	"log/slog"
	"net/http"

	"github.com/sapiderman/seed-go/internal/handlers"
	"github.com/sapiderman/seed-go/static"
	"github.com/sapiderman/seed-go/static/web"
)

// Router is a wrapper for all the router connections
type Router struct {
	Router   *http.ServeMux     // point to ServeMux
	Handlers *handlers.Handlers // point to handlers
}

// NewRouter get new Instance
func NewRouter() *Router {
	return &Router{}
}

// InitRoutes creates our routes
func InitRoutes(router *Router) {
	slog.With("module", "router", "fn", "InitRoutes()").Info("Initializing routes...")

	r := router.Router
	rh := router.Handlers

	// health check endpoint. Not in a version path as it will seems to be a permanent endpoint (famous last words)
	h := handlers.NewHealth()
	r.HandleFunc("/health", h.Handler)
	r.HandleFunc("/{$}", handlers.Hello)

	// v1 APIs
	r.HandleFunc("GET /v1/hello", handlers.Hello)
	r.HandleFunc("GET /v1/time", handlers.GetTime)
	r.HandleFunc("GET /v1/timeout", handlers.GetTimeOut)

	r.HandleFunc("GET /v1/users", rh.ListUsers)
	r.HandleFunc("GET /v1/devices", rh.ListDevices)
	r.HandleFunc("POST /v1/user", rh.AddUser)
	r.HandleFunc("POST /v1/device", rh.AddDevice)

	r.HandleFunc("POST /v1/callback/kredini", rh.CallBackKredini)
	r.HandleFunc("POST /v1/checkout/inquiry", rh.TransactionEngine)
	r.HandleFunc("POST /v1/onboarding", rh.Onboarding)

	// static file handlers, embedded under static/
	r.Handle("/web/", http.StripPrefix("/web/", http.FileServer(http.FS(web.StaticWeb))))
	r.Handle("/docs/", http.StripPrefix("/docs/", http.FileServer(static.GetFileSystem())))
}
