package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error

	ListWithRepeatRule(ctx context.Context) ([]taskdomain.Task, error)
	ListAll(ctx context.Context) ([]taskdomain.Task, error)
	ListActive(ctx context.Context) ([]taskdomain.Task, error)
	ListToday(ctx context.Context) ([]taskdomain.Task, error)
	ListUpcoming(ctx context.Context) ([]taskdomain.Task, error)
	ListUnscheduled(ctx context.Context) ([]taskdomain.Task, error)
	ListOverdue(ctx context.Context) ([]taskdomain.Task, error)
	ListTemplates(ctx context.Context) ([]taskdomain.Task, error)

	ExistsInstance(ctx context.Context, parentID int64, scheduledDate time.Time) (bool, error)
	DeleteFutureInstances(ctx context.Context, parentID int64) error
	DeleteSeries(ctx context.Context, taskID int64) error
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter taskdomain.TaskFilter) ([]taskdomain.Task, error)
	DeleteSeries(ctx context.Context, taskID int64) error
}

type CreateInput struct {
	Title         string
	Description   string
	Status        taskdomain.Status
	ScheduledDate *time.Time
	RepeatRule    *taskdomain.RepeatRule
}

type UpdateInput struct {
	Title         string
	Description   string
	Status        taskdomain.Status
	ScheduledDate *time.Time
	RepeatRule    *taskdomain.RepeatRule
}
