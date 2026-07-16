package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/muafa7/pulse/internal/server"
)

func main() {
	srv := server.New()

	log.Printf("Starting server on %s", srv.Addr)

	if err := srv.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
