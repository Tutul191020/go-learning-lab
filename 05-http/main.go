package main

import (
	"errors"
	"log"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("listening on http://localhost:8080")
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}

	// TODO:
	// 1. Add POST /api/v1/users and GET /api/v1/users.
	// 2. Validate request JSON and return consistent errors.
	// 3. Add logging, request ID, and recovery middleware.
	// 4. Test the handlers with httptest.
	// 5. Add graceful shutdown on SIGINT.
}
