package main

import (
	"fmt"
	"net/http"
	"strings"
)

// Greet는 이름을 받아 인사말을 만든다. 이름이 비면 "tekton"을 쓴다.
func Greet(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "tekton"
	}
	return fmt.Sprintf("hello, %s!", name)
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, Greet(r.URL.Query().Get("name")))
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	return mux
}
