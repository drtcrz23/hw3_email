package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"service/internal/notes"
)

func RegisterREST(mux *http.ServeMux, svc *notes.Service) {
	mux.HandleFunc("/api/notes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			list, err := svc.List(r.Context())
			if err != nil {
				http.Error(w, "internal", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(list)
			return
		case http.MethodPost:
			var n notes.Note
			if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
				http.Error(w, "bad request", http.StatusBadRequest); return
			}
			if n.ID == "" {
				http.Error(w, "id required", http.StatusBadRequest); return
			}
			if err := svc.Create(r.Context(), &n); err != nil {
				http.Error(w, "internal", http.StatusInternalServerError); return
			}
			w.WriteHeader(http.StatusCreated); return
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
	})

	mux.HandleFunc("/api/notes/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/api/notes/")
		switch r.Method {
		case http.MethodGet:
			n, err := svc.Get(r.Context(), id)
			if err != nil {
				http.Error(w, "not found", http.StatusNotFound); return
			}
			w.Header().Set("Content-Type", "application/json"); _ = json.NewEncoder(w).Encode(n)
		case http.MethodDelete:
			if err := svc.Delete(r.Context(), id); err != nil {
				http.Error(w, "internal", http.StatusInternalServerError); return
			}
			w.WriteHeader(http.StatusNoContent)
		case http.MethodPut:
			var n notes.Note
			if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
				http.Error(w, "bad request", http.StatusBadRequest); return
			}
			n.ID = id
			if err := svc.Update(r.Context(), &n); err != nil {
				http.Error(w, "internal", http.StatusInternalServerError); return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
