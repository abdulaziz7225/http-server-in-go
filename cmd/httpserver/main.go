package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/httpserver/internal/contextkey"
	"example.com/httpserver/internal/server"
)

func main() {
	handler := server.NewRouter()

	baseCtx := context.Background()
	server := &http.Server{
		Addr:         ":3333",
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
		BaseContext: func(l net.Listener) context.Context {
			baseCtx = context.WithValue(baseCtx, contextkey.ServerAddr, l.Addr().String())
			return baseCtx
		},
	}

	go func() {
		fmt.Println("Server started on :3333")
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			fmt.Printf("server closed\n")
		} else if err != nil {
			fmt.Printf("error listening for server: %s\n", err)
		}
	} ()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Block until signal is received
	<-quit
	fmt.Println("Server is shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30 * time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		fmt.Printf("Server forced to shutdown: %s\n", err)
	}

	fmt.Println("Server stopped")
}
