package main

import (
	"log"

	"github.com/muafa7/pulse/internal/server"
)

func main() {
	srv := server.New()

	log.Println("Starting server on :8080")

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
