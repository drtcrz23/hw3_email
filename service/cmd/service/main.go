package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"service/internal/api"
	"service/internal/notes"
	"service/internal/storage"

	"google.golang.org/grpc"
)

func main() {
	// env
	dsn := os.Getenv("DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@db:5432/notes?sslmode=disable"
	}

	// init storage with 2s timeout
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	st, err := storage.NewPostgres(ctx, dsn)
	if err != nil {
		log.Fatalf("storage init failed: %v", err)
	}

	svc := notes.New(st)

	// HTTP server (REST + SOAP)
	mux := http.NewServeMux()
	api.RegisterREST(mux, svc)
	api.RegisterSOAP(mux, svc)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	})

	httpSrv := &http.Server{
		Addr:         ":8000",
		Handler:      api.LoggingMiddleware(api.TimeoutMiddleware(mux, 2*time.Second)),
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		IdleTimeout:  10 * time.Second,
	}

	go func() {
		log.Printf("HTTP listening :8000")
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	// gRPC server
	lis, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatalf("gRPC listen: %v", err)
	}
	grpcSrv := grpc.NewServer(grpc.UnaryInterceptor(api.GRPCTimeoutUnaryInterceptor(2*time.Second)))
	api.RegisterGRPC(grpcSrv, svc)

	log.Println("gRPC listening :9000")
	if err := grpcSrv.Serve(lis); err != nil {
		log.Fatalf("grpc serve: %v", err)
	}
}
