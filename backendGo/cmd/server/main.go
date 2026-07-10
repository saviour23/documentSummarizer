// Command server runs the Document Summarizer API: a Go port of the
// Python/FastAPI backend under backend/app, providing the same
// /health, /summarize, /summarize-stream and /chat-stream endpoints
// backed by AWS Bedrock.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"documentsummarizer/backendgo/internal/api"
	"documentsummarizer/backendgo/internal/app"
	"documentsummarizer/backendgo/internal/config"
	"documentsummarizer/backendgo/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	bedrockClient, err := service.NewBedrockClient(ctx, cfg)
	if err != nil {
		return err
	}

	handler := api.NewHandler(service.NewValidator(), bedrockClient)
	router := app.NewRouter(handler, cfg)

	srv := &http.Server{
		Addr:         cfg.Host + ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 0, // summary/chat streams can legitimately run long
		IdleTimeout:  120 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		log.Printf("Document Summarizer API listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			return
		}
		serveErr <- nil
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	return <-serveErr
}
