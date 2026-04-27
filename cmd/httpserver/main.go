package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"

	"example.com/httpserver/internal/contextkey"
	"example.com/httpserver/internal/server"
)

func main() {
	handler := server.NewRouter()
	
	ctx := context.Background()
	serverOne := &http.Server{
		Addr:    ":3333",
		Handler: handler,
		BaseContext: func(l net.Listener) context.Context {
			ctx = context.WithValue(ctx, contextkey.ServerAddr, l.Addr().String())
			return ctx
		},
	}

	err := serverOne.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error listening for server: %s\n", err)
	}
}
