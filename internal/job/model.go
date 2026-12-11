package job

import "time"

type Job struct{
	ID string
	Type string
	Payload string
	Status Status
	Attempts int
	MaxRetries int
	Error string
	CreatedAt time.Time
	UpdatedAt time.Time
}