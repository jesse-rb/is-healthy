package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	is_healthy "github.com/jesse-rb/is-healthy/is-healthy"
)

func main() {
	handlerIsHealthy := is_healthy.NewHandler()

	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}

	mux := http.NewServeMux()
	mux.HandleFunc(fmt.Sprintf("/%s/health", handlerIsHealthy.Prefix), handlerIsHealthy.Health)

	s := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Cancelled on SIGINT (Ctrl+C) or SIGTERM (e.g. Docker/Kubernetes stop).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Listen and serve
	chanServerErr := make(chan error, 1)
	go func() {
		log.Printf("listening on port %s\n", addr)
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			chanServerErr <- err
		}
		close(chanServerErr)
	}()

	select {
	case err := <-chanServerErr: // Server error
		if err != nil {
			log.Fatalf("server error: %v", err)
		}
		return
	case <-ctx.Done():
		stop() // A second interrupt force quits
		log.Println("shutdown signal received, stopping server...")
	}

	// Allow some time to close server gracefully
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v; force closing", err)
		if err = s.Close(); err != nil {
			log.Printf("force lose failed: %v; force exiting", err)
		}
		os.Exit(1)
	}

	log.Println("server stopped gracefully")
}
