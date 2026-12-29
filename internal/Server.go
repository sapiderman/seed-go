package internal

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sapiderman/seed-go/internal/config"
	"github.com/sapiderman/seed-go/internal/connector"
	"github.com/sapiderman/seed-go/internal/handlers"
	"github.com/sapiderman/seed-go/internal/logger"
	"github.com/sapiderman/seed-go/internal/middlewares"
	"github.com/sapiderman/seed-go/internal/router"
)

var (
	// StartUpTime records first ime up
	startUpTime time.Time
	// ServerVersion is a semver versioning
	serverVersion string
	// HTTPServer object
	HTTPServer *http.Server
	// AppRouter object
	appRouter *router.Router
	// AppHandlers is all the handlera
	appHandlers *handlers.Handlers
	// Address of server
	address string
	// Pgx Deriver
	pgxRepo *connector.PgxPool
)

// InitializeServer initializes all server connections
func InitializeServer() error {
	logf := slog.With("module", "server", "fn", "InitializeServer")

	startUpTime = time.Now()

	if err := config.Load(); err != nil {
		return err
	}
	logger.ConfigureLogging()
	serverVersion = config.C.App.Version

	appRouter = router.NewRouter()
	appRouter.Router = http.NewServeMux()

	logf.Info("connecting database...")

	ctx := context.Background()
	repo, err := connector.PgxNewConnection(ctx)
	if err != nil {
		logf.Error("database connection failed", "err", err)
		return err
	}
	pgxRepo = repo

	appHandlers = handlers.NewHandlers(repo)
	appRouter.Handlers = appHandlers

	logf.Info("initializing routes...")
	router.InitRoutes(appRouter)

	address = fmt.Sprintf("%s:%s", config.C.Server.Host, config.C.Server.Port)
	HTTPServer = &http.Server{
		Addr:         address,
		WriteTimeout: time.Duration(config.C.Server.WriteTimeout) * time.Second,
		ReadTimeout:  time.Duration(config.C.Server.ReadTimeout) * time.Second,
		IdleTimeout:  time.Second * 60,
		Handler: middlewares.ContextStart(
			middlewares.MyLogger(
				middlewares.ContextEnd(appRouter.Router),
			),
		),
	}

	return nil
}

// shutdownServer handles shutdown gracefully, clossing connections, flushing caches etc.
func shutdownServer() error {
	logf := slog.With("module", "server", "fn", "shutdownServer")

	ctx := context.Background()

	pgxRepo.PgxCloseConnection(ctx)

	logf.Info("done: db closed")

	return nil
}

// StartServer starts listening at given port
func StartServer() {

	var wait time.Duration
	logf := slog.With("module", "server", "fn", "StartServer")

	logf.Info("initializing server...")
	err := InitializeServer()
	if err != nil {
		logf.Error("initialization failed", "err", err)
		os.Exit(1)
	}
	defer shutdownServer()

	logf.Info("starting server...")
	logf.Info("server config", "app_version", serverVersion, "address", address)
	// Run our server in a goroutine so that it doesn't block.
	go func() {
		if err := HTTPServer.ListenAndServe(); err != nil {
			logf.Error("http server error", "err", err)
		}
	}()

	gracefulStop := make(chan os.Signal, 1)
	// We'll accept graceful shutdowns when quit via SIGINT (Ctrl+C)
	// SIGKILL, SIGQUIT or SIGTERM (Ctrl+/) will not be caught.
	signal.Notify(gracefulStop, os.Interrupt)
	signal.Notify(gracefulStop, syscall.SIGTERM)
	signal.Notify(gracefulStop, syscall.SIGINT)

	// Block until we receive our signal.
	<-gracefulStop

	// Create a deadline to wait for.
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	// Doesn't block if no connections, but will otherwise wait
	// until the timeout deadline.
	HTTPServer.Shutdown(ctx)
	// Optionally, you could run srv.Shutdown in a goroutine and block on
	// <-ctx.Done() if your application should wait for other services
	// to finalize based on context cancellation.
	logf.Info("shutting down........ bye")

	t := time.Now()
	upTime := t.Sub(startUpTime)
	fmt.Println(" ***** server was up for : ", upTime.String(), " *******")
	os.Exit(0)
}
