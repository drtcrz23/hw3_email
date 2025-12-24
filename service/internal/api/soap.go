package api

import (
	"encoding/xml"
	"io"
	"net/http"

	"service/internal/notes"
)

type soapRequest struct {
	XMLName xml.Name `xml:"GetNotesList"`
}

type soapResponse struct {
	XMLName xml.Name     `xml:"NotesResponse"`
	Notes   []notes.Note `xml:"Note"`
}

func RegisterSOAP(mux *http.ServeMux, svc *notes.Service) {
	mux.HandleFunc("/api/soap/notes", func(w http.ResponseWriter, r *http.Request) {
		// accept POST only
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		var req soapRequest
		if err := xml.Unmarshal(body, &req); err != nil {
			// not strict — if parsing fails, still return list
		}
		notesList, err := svc.List(r.Context())
		if err != nil {
			http.Error(w, "internal", http.StatusInternalServerError)
			return
		}
		resp := soapResponse{Notes: make([]notes.Note, 0, len(notesList))}
		for _, n := range notesList {
			resp.Notes = append(resp.Notes, *n)
		}
		output, _ := xml.MarshalIndent(resp, "", "  ")
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(xml.Header))
		_, _ = w.Write(output)
		_, _ = w.Write([]byte("/n"))
	})
}
