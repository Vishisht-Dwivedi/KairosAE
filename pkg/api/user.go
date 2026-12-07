package api

import "time"

type User struct {
	ID			UserID
	Username 	string
	Role		string
	CreatedAt 	time.Time
}