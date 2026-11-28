package main

import (
	"context"
	"docdigitalsign/internal/auth"
	"docdigitalsign/internal/completion"
	"docdigitalsign/internal/documents"
	"docdigitalsign/internal/signing"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatal("invalid database configuration")
	}
	defer pool.Close()
	mux := http.NewServeMux()
	auth.Routes(mux, pool)
	documents.Routes(mux, pool)
	signing.Routes(mux, pool)
	go completion.Run(context.Background(), pool)
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		w.Header().Set("Content-Type", "application/json")
		if err := pool.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"ready":false}`))
			return
		}
		w.Write([]byte(`{"ready":true}`))
	})
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("API listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
