package runtime

import (
	"context"

	"github.com/Vishisht-Dwivedi/KairosAE/pkg/api"
)

type Runtime interface {
	Start(ctx context.Context, env *api.Environment) error
	Stop(ctx context.Context, env *api.Environment) error
}
