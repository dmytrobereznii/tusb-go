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
	"github.com/dmytrobereznii/tusb-go/internal/storage/disk"
	"github.com/dmytrobereznii/tusb-go/internal/storage/stub"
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

	var storage api.Storage
	switch os.Getenv("STORAGE_DRIVER") {
	case "disk":
		storage = disk.NewStorage("storage/tmp/")
	case "gcs":
		return fmt.Errorf("gcs not configured")
	default:
		storage = stub.NewStorage()
	}

	h := api.NewHandler(storage)
	httpServer := &http.Server{Addr: ":8080", Handler: newServer(h)}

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
			fmt.Fprintf(os.Stderr, "error shutting down: %storage\n", err)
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

func newServer(h *api.Handler) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux, h)
	var handler http.Handler = mux
	handler = middleware.WithTusHeaders(handler)
	return handler
}

func addRoutes(mux *http.ServeMux, h *api.Handler) {
	mux.HandleFunc("GET /api/v1/healthz", h.HandleHealthz)
	mux.HandleFunc("PUT /api/v1/files", h.HandleUpload)
	mux.HandleFunc("GET /api/v1/files/{location}", h.HandleDownload)
}
