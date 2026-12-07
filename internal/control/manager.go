package control

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/Vishisht-Dwivedi/KairosAE/internal/runtime"
	"github.com/Vishisht-Dwivedi/KairosAE/internal/storage"
	"github.com/Vishisht-Dwivedi/KairosAE/pkg/api"
)

var (
	ErrInvalidState = errors.New("invalid environment state")
	ErrInvalidInput = errors.New("invalid input")
)

type Manager struct {
	store   storage.Store
	runtime runtime.Runtime
}

func NewManager(store storage.Store, rt runtime.Runtime) *Manager {
	return &Manager{
		store:   store,
		runtime: rt,
	}
}

func generateID() (string, error) {
	bytes := make([]byte, 16)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "env_" + hex.EncodeToString(bytes), nil
}

func (m *Manager) CreateEnvironment(ctx context.Context, userID api.UserID, workspaceIDs []api.WorkspaceID) (*api.Environment, error) {
	if userID == "" {
		return nil, ErrInvalidInput
	}
	id, err := generateID()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	env := &api.Environment{
		ID:           api.EnvironmentID(id),
		UserID:       userID,
		WorkspaceIDs: workspaceIDs,
		State:        api.StateCreated,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := m.store.Create(ctx, env); err != nil {
		return nil, err
	}
	return env, nil
}

func (m *Manager) GetEnvironment(ctx context.Context, id api.EnvironmentID) (*api.Environment, error) {
	return m.store.Get(ctx, id)
}

func (m *Manager) ListEnvironments(ctx context.Context, userID api.UserID) ([]*api.Environment, error) {
	return m.store.List(ctx, userID)
}

func (m *Manager) StartEnvironment(ctx context.Context, id api.EnvironmentID) error {
	env, err := m.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if env.State != api.StateCreated && env.State != api.StateStopped {
		return ErrInvalidState
	}
	if err := m.runtime.Start(ctx, env); err != nil {
		return err
	}
	env.State = api.StateRunning
	env.UpdatedAt = time.Now()
	return m.store.Update(ctx, env)
}

func (m *Manager) StopEnvironment(ctx context.Context, id api.EnvironmentID) error {
	env, err := m.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if env.State != api.StateRunning {
		return ErrInvalidState
	}
	if err := m.runtime.Stop(ctx, env); err != nil {
		return err
	}
	env.State = api.StateStopped
	env.UpdatedAt = time.Now()
	return m.store.Update(ctx, env)
}

func (m *Manager) DestroyEnvironment(ctx context.Context, id api.EnvironmentID) error {
	env, err := m.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if env.State == api.StateRunning || env.State == api.StateSuspending || env.State == api.StateRestoring {
		return ErrInvalidState
	}
	return m.store.Delete(ctx, id)
}
