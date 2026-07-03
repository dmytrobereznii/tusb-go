package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/dmytrobereznii/tusb-go/internal/api"
	"github.com/dmytrobereznii/tusb-go/internal/middleware"
)

func main() {
	if err := run(context.Background()); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	ch := make(chan error, 1)

	httpServer := &http.Server{Addr: ":8080", Handler: newServer()}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	wg := sync.WaitGroup{}
	wg.Add(1)

	go func() {
		defer wg.Done()
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			fmt.Fprintf(os.Stderr, "error shutting down: %s\n", err)
		}
	}()

	var runErr error

	select {
	case <-ctx.Done():
	case err := <-ch:
		runErr = err
		stop()
	}

	wg.Wait()

	return runErr
}

func newServer() http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux)
	var handler http.Handler = mux
	handler = middleware.WithTusHeaders(handler)
	return handler
}

func addRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/healthz", api.HandleHealthz())
	mux.HandleFunc("PUT /api/v1/files", api.HandleUpload())
	mux.HandleFunc("GET /api/v1/files/{location}", api.HandleDownload())
}
