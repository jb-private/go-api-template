package example

import (
	"context"
	"github.com/CravingCollector-Inc/go-api-template/internal/exception"
	"github.com/google/uuid"
	"strings"
	"time"
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }
func (s *Service) Create(ctx context.Context, name string) (Example, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Example{}, exception.Invalid("name은 필수입니다.")
	}
	return s.repo.Create(ctx, Example{ID: uuid.NewString(), Name: name, CreatedAt: time.Now().UTC()})
}
func (s *Service) Get(ctx context.Context, id string) (Example, error) { return s.repo.Get(ctx, id) }
