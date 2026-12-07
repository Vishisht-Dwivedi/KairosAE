package api

import "time"

type Workspace struct {
	ID			WorkspaceID
	UserID		UserID
	Path		string
	CreatedAt 	time.Time
	UpdatedAt 	time.Time
}