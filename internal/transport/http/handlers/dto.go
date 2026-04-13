package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title         string                 `json:"title"`
	Description   string                 `json:"description"`
	ScheduledDate *time.Time             `json:"scheduled_date"`
	Status        taskdomain.Status      `json:"status"`
	RepeatRule    *taskdomain.RepeatRule `json:"repeat_rule,omitempty"`
}

type taskDTO struct {
	ID            int64                  `json:"id"`
	ParentTaskID  *int64                 `json:"parent_task_id,omitempty"`
	Title         string                 `json:"title"`
	ScheduledDate *time.Time             `json:"scheduled_date"`
	Description   string                 `json:"description"`
	Status        taskdomain.Status      `json:"status"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
	RepeatRule    *taskdomain.RepeatRule `json:"repeat_rule,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	dto := taskDTO{
		ID:           task.ID,
		ParentTaskID: task.ParentTaskID,
		Title:        task.Title,
		Description:  task.Description,
		Status:       task.Status,
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
		RepeatRule:   task.RepeatRule,
	}

	if task.ParentTaskID != nil || task.RepeatRule == nil {
		dto.ScheduledDate = task.ScheduledDate
	}

	return dto
}

type taskListQuery struct {
	Filter string `json:"filter"`
}
