package email

import (
	"context"
	"fmt"
	"log"
	"time"

	"email-service/internal/notes"
)

type Service struct {
	emailAddr string
	storage   notes.Storage
}

func New(emailAddr string, storage notes.Storage) *Service {
	return &Service{
		emailAddr: emailAddr,
		storage:   storage,
	}
}

func (s *Service) SendNote(ctx context.Context, noteID string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	note, err := s.storage.Get(ctx, noteID)
	if err != nil {
		return fmt.Errorf("failed to get note: %w", err)
	}

	log.Printf("[EMAIL] Sending note to %s: ID=%s, Description=%s", s.emailAddr, note.ID, note.Description)

	time.Sleep(100 * time.Millisecond)

	log.Printf("[EMAIL] Note sent successfully to %s", s.emailAddr)
	return nil
}
