package handlers

import (
	"fmt"
	"io"
	"net/http"

	"example.com/httpserver/internal/contextkey"
)

func GetRoot(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	fmt.Printf("%s: got / request\n", ctx.Value(contextkey.ServerAddr))
	io.WriteString(w, "This is my website!\n")
}

func GetHello(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	fmt.Printf("%s: got /hello request\n", ctx.Value(contextkey.ServerAddr))
	io.WriteString(w, "Hello, HTTP!\n")
}
