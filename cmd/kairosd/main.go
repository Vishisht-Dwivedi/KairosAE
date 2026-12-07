package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Vishisht-Dwivedi/KairosAE/internal/control"
	kruntime "github.com/Vishisht-Dwivedi/KairosAE/internal/runtime"
	"github.com/Vishisht-Dwivedi/KairosAE/internal/storage"
	"github.com/Vishisht-Dwivedi/KairosAE/pkg/api"
)

func main() {
	store := storage.NewMemoryStore()
	rt := &kruntime.StubRuntime{}
	manager := control.NewManager(store, rt)
	env, err := manager.CreateEnvironment(context.Background(), "user_001", []api.WorkspaceID{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created environment: %s\n", env.ID)
	fmt.Printf("Environment state: %s\n", env.State)

}
