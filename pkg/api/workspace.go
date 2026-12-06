package api

import "time"

type Workspace struct {
	ID			string
	UserID		string
	Path		string
	CreatedAt 	time.Time
	UpdatedAt 	time.Time
}