package domain

import "time"

type News struct {
	ID          int64
	Title       string
	Description string
	CreatedAt   time.Time
}
