package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"example.com/pz12-swagger/internal/core/service"
	httpx "example.com/pz12-swagger/internal/http"
	"example.com/pz12-swagger/internal/http/handlers"
	"example.com/pz12-swagger/internal/repo"
)

// @title PZ12 Notes API
// @version 1.0
// @description Учебный CRUD для заметок. Источник документации - аннотации Go; хранилище находится в памяти процесса.
// @BasePath /api/v1
// @schemes http
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := strings.TrimSpace(os.Getenv("APP_ADDR"))
	if addr == "" {
		addr = ":8083"
	}

	repository := repo.NewNoteRepoMem()
	noteService := service.NewNoteService(repository)
	handler := handlers.NewHandler(noteService)
	router := httpx.NewRouter(handler)

	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- server.Serve(listener)
	}()

	log.Println("In-memory note repository is ready")
	log.Printf("Listening on %s", addr)
	log.Println("Swagger UI: /docs")

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve: %w", err)

	case <-ctx.Done():
		log.Println("Shutting down server")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return fmt.Errorf("shutdown: %w", err)
	}

	log.Println("Server stopped")
	return nil
}
