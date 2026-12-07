package api

import "time"

type Environment struct {
	ID				EnvironmentID
	UserID			UserID
	WorkspaceIDs	[]WorkspaceID
	State			EnvironmentState
	CreatedAt 		time.Time
	UpdatedAt 		time.Time
}