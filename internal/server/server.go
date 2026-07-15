package server

import (
	"net/http"
)

func New() *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Analytics Instrumentation API"))
	})

	return &http.Server{
		Addr:    ":8888",
		Handler: mux,
	}
}
