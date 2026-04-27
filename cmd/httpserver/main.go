package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"example.com/httpserver/internal/contextkey"
	"example.com/httpserver/internal/server"
)

func main() {
	handler := server.NewRouter()

	ctx := context.Background()
	server := &http.Server{
		Addr:         ":3333",
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  10 * time.Second,
		BaseContext: func(l net.Listener) context.Context {
			ctx = context.WithValue(ctx, contextkey.ServerAddr, l.Addr().String())
			return ctx
		},
	}

	fmt.Println("Server started on :3333")
	err := server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error listening for server: %s\n", err)
	}
}
