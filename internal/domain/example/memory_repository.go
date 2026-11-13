package example

import (
	"context"
	"github.com/CravingCollector-Inc/go-api-template/internal/exception"
	"sync"
)

type MemoryRepository struct {
	mu    sync.RWMutex
	items map[string]Example
}

func NewMemoryRepository() *MemoryRepository { return &MemoryRepository{items: map[string]Example{}} }
func (r *MemoryRepository) Create(_ context.Context, e Example) (Example, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[e.ID] = e
	return e, nil
}
func (r *MemoryRepository) Get(_ context.Context, id string) (Example, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.items[id]
	if !ok {
		return Example{}, exception.NotFound("리소스를 찾을 수 없습니다.")
	}
	return e, nil
}
