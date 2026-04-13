package task

import (
	"time"
)

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID            int64       `json:"id"`
	ParentTaskID  *int64      `json:"parent_task_id,omitempty"`
	Title         string      `json:"title"`
	Description   string      `json:"description"`
	Status        Status      `json:"status"`
	ScheduledDate *time.Time  `json:"scheduled_date,omitempty"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
	RepeatRule    *RepeatRule `json:"repeat_rule"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

type TaskFilter string

const (
	FilterAll         TaskFilter = "all"
	FilterActive      TaskFilter = "active"
	FilterToday       TaskFilter = "today"
	FilterUpcoming    TaskFilter = "upcoming"
	FilterUnscheduled TaskFilter = "unscheduled"
	FilterOverdue     TaskFilter = "overdue"
	FilterTemplates   TaskFilter = "templates"
)

func (f TaskFilter) Valid() bool {
	switch f {
	case FilterAll, FilterActive, FilterToday, FilterUpcoming,
		FilterUnscheduled, FilterOverdue, FilterTemplates:
		return true
	default:
		return false
	}
}
