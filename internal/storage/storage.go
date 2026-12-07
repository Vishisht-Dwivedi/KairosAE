package storage

import (
	"context"
	"github.com/Vishisht-Dwivedi/KairosAE/pkg/api"
)

type Store interface {
	Create(ctx context.Context, env *api.Environment) error
	Get(ctx context.Context, id api.EnvironmentID) (*api.Environment, error)
	List(ctx context.Context, userId api.UserID) ([]*api.Environment, error)
	Update(ctx context.Context, env *api.Environment) error
	Delete(ctx context.Context, id api.EnvironmentID) error
}