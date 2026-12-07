package runtime

import (
	"context"

	"github.com/Vishisht-Dwivedi/KairosAE/pkg/api"
)

type StubRuntime struct{}

func (r *StubRuntime) Start(ctx context.Context, env *api.Environment) error {
	return nil
}

func (r *StubRuntime) Stop(ctx context.Context, env *api.Environment) error {
	return nil
}
