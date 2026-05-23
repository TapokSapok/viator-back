package domain

import "time"

type Log struct {
	ID string

	Email    *string
	Password *string

	CreatedAt *time.Time
}
