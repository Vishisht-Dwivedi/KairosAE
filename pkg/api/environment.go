package api

import "time"

type Environment struct {
	ID				string
	UserID			string
	WorkspaceIDs	[]string
	State			EnvironmentState
	CreatedAt 		time.Time
	UpdatedAt 		time.Time
}