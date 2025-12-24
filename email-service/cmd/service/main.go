package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"email-service/internal/email"
	"email-service/internal/notes"
)

func main() {
	dsn := os.Getenv("DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@db:5432/notes?sslmode=disable"
	}

	emailAddr := os.Getenv("EMAIL_ADDRESS")
	if emailAddr == "" {
		emailAddr = "notes@example.com"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	st, err := notes.NewPostgresStorage(ctx, dsn)
	if err != nil {
		log.Fatalf("storage init failed: %v", err)
	}

	emailSvc := email.New(emailAddr, st)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			NoteID string `json:"note_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		if err := emailSvc.SendNote(r.Context(), req.NoteID); err != nil {
			log.Printf("failed to send note: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "sent"})
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	})

	httpSrv := &http.Server{
		Addr:         ":8000",
		Handler:      mux,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		IdleTimeout:  10 * time.Second,
	}

	log.Printf("Email service listening :8000 (email: %s)", emailAddr)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("http server error: %v", err)
	}
}
