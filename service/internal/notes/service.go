package notes

import (
	"context"
	"time"
)

type Note struct {
	ID          string `json:"id" xml:"id"`
	Description string `json:"description" xml:"description"`
}

type Storage interface {
	Create(context.Context, *Note) error
	Get(context.Context, string) (*Note, error)
	List(context.Context) ([]*Note, error)
	Update(context.Context, *Note) error
	Delete(context.Context, string) error
}

type Service struct {
	st Storage
}

func New(st Storage) *Service { return &Service{st: st} }

func (s *Service) ctx(c context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c, 2*time.Second)
}

func (s *Service) Create(c context.Context, n *Note) error {
	ctx, cancel := s.ctx(c); defer cancel()
	return s.st.Create(ctx, n)
}

func (s *Service) Get(c context.Context, id string) (*Note, error) {
	ctx, cancel := s.ctx(c); defer cancel()
	return s.st.Get(ctx, id)
}

func (s *Service) List(c context.Context) ([]*Note, error) {
	ctx, cancel := s.ctx(c); defer cancel()
	return s.st.List(ctx)
}

func (s *Service) Update(c context.Context, n *Note) error {
	ctx, cancel := s.ctx(c); defer cancel()
	return s.st.Update(ctx, n)
}

func (s *Service) Delete(c context.Context, id string) error {
	ctx, cancel := s.ctx(c); defer cancel()
	return s.st.Delete(ctx, id)
}
