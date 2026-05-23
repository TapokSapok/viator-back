package main

import (
	"log"
	"net/http"
	"time"
	"viator/internal/handler/httpapi"
)

func main() {
	// ctx := context.Background()
	// cfg := config.Load()

	router := httpapi.NewRouter()

	srv := http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
