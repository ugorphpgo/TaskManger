package task

import "time"

type Task struct {
	name      string
	status    string
	createdAt time.Time
}
