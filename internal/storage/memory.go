package storage

import (
	"context"
	"errors"
	"sync"

	"github.com/Vishisht-Dwivedi/KairosAE/pkg/api"
)

var (
	ErrNotFound      = errors.New("environment not found")
	ErrAlreadyExists = errors.New("environment already exists")
)

type MemoryStore struct {
	mu           sync.RWMutex
	environments map[api.EnvironmentID]*api.Environment
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		environments: make(map[api.EnvironmentID]*api.Environment),
	}
}

func (s *MemoryStore) Create(ctx context.Context, env *api.Environment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, exists := s.environments[env.ID]; exists {
		return ErrAlreadyExists
	}
	copy := *env
	copy.WorkspaceIDs = append([]api.WorkspaceID(nil), env.WorkspaceIDs...)
	s.environments[env.ID] = &copy
	return nil
}

func (s *MemoryStore) Get(ctx context.Context, id api.EnvironmentID) (*api.Environment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	env, exists := s.environments[id]
	if !exists {
		return nil, ErrNotFound
	}
	copy := *env
	copy.WorkspaceIDs = append([]api.WorkspaceID(nil), env.WorkspaceIDs...)
	return &copy, nil
}

func (s *MemoryStore) List(ctx context.Context, userID api.UserID) ([]*api.Environment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var result []*api.Environment
	for _, env := range s.environments {
		if env.UserID != userID {
			continue
		}
		copy := *env
		copy.WorkspaceIDs = append([]api.WorkspaceID(nil), env.WorkspaceIDs...)
		result = append(result, &copy)
	}
	return result, nil
}

func (s *MemoryStore) Update(ctx context.Context, env *api.Environment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, exists := s.environments[env.ID]; !exists {
		return ErrNotFound
	}
	copy := *env
	copy.WorkspaceIDs = append([]api.WorkspaceID(nil), env.WorkspaceIDs...)
	s.environments[env.ID] = &copy
	return nil
}

func (s *MemoryStore) Delete(ctx context.Context, id api.EnvironmentID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}
	if _, exists := s.environments[id]; !exists {
		return ErrNotFound
	}
	delete(s.environments, id)
	return nil
}
