package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type listConfig struct {
	baseQuery  string
	conditions []string
	orderBy    string
	args       []interface{}
}

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, status, scheduled_date, created_at, updated_at, repeat_rule, parent_task_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, parent_task_id, title, description, status, scheduled_date, created_at, updated_at, repeat_rule
	`

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status,
		task.ScheduledDate, task.CreatedAt, task.UpdatedAt, task.RepeatRule, task.ParentTaskID,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, parent_task_id, title, description, status, scheduled_date, created_at, updated_at, repeat_rule
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			scheduled_date = $4,
			updated_at = $5,
			repeat_rule = $6
		WHERE id = $7
		RETURNING id, parent_task_id, title, description, status, scheduled_date, created_at, updated_at, repeat_rule
	`

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status,
		task.ScheduledDate, task.UpdatedAt, task.RepeatRule, task.ID)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) ListAll(ctx context.Context) ([]taskdomain.Task, error) {
	return r.list(ctx, listConfig{
		baseQuery: `
            SELECT id, parent_task_id, title, description, status, scheduled_date, created_at, updated_at, repeat_rule
            FROM tasks
        `,
		orderBy: "ORDER BY scheduled_date ASC NULLS LAST, id DESC",
	})
}

func (r *Repository) ListActive(ctx context.Context) ([]taskdomain.Task, error) {
	return r.list(ctx, listConfig{
		baseQuery: `
            SELECT id, parent_task_id, title, description, status, scheduled_date, created_at, updated_at, repeat_rule
            FROM tasks
        `,
		conditions: []string{
			"(repeat_rule IS NULL OR parent_task_id IS NOT NULL)",
			"status != 'done'",
		},
		orderBy: "ORDER BY scheduled_date ASC NULLS LAST, id DESC",
	})
}

func (r *Repository) ListTemplates(ctx context.Context) ([]taskdomain.Task, error) {
	return r.list(ctx, listConfig{
		baseQuery: `
            SELECT id, parent_task_id, title, description, status, scheduled_date, created_at, updated_at, repeat_rule
            FROM tasks
        `,
		conditions: []string{
			"repeat_rule IS NOT NULL",
			"parent_task_id IS NULL",
		},
		orderBy: "ORDER BY id DESC",
	})
}

func (r *Repository) ListToday(ctx context.Context) ([]taskdomain.Task, error) {
	return r.list(ctx, listConfig{
		baseQuery: `
            SELECT id, parent_task_id, title, description, status, scheduled_date, created_at, updated_at, repeat_rule
            FROM tasks
        `,
		conditions: []string{
			"(repeat_rule IS NULL OR parent_task_id IS NOT NULL)",
			"status != 'done'",
			"scheduled_date::date = CURRENT_DATE",
		},
		orderBy: "ORDER BY scheduled_date ASC",
	})
}

func (r *Repository) ListUpcoming(ctx context.Context) ([]taskdomain.Task, error) {
	return r.list(ctx, listConfig{
		baseQuery: `
            SELECT id, parent_task_id, title, description, status, scheduled_date, created_at, updated_at, repeat_rule
            FROM tasks
        `,
		conditions: []string{
			"(repeat_rule IS NULL OR parent_task_id IS NOT NULL)",
			"status != 'done'",
			"scheduled_date > CURRENT_DATE",
		},
		orderBy: "ORDER BY scheduled_date ASC",
	})
}

func (r *Repository) ListUnscheduled(ctx context.Context) ([]taskdomain.Task, error) {
	return r.list(ctx, listConfig{
		baseQuery: `
            SELECT id, parent_task_id, title, description, status, scheduled_date, created_at, updated_at, repeat_rule
            FROM tasks
        `,
		conditions: []string{
			"(repeat_rule IS NULL OR parent_task_id IS NOT NULL)",
			"scheduled_date IS NULL",
			"status != 'done'",
		},
		orderBy: "ORDER BY id DESC",
	})
}

func (r *Repository) ListOverdue(ctx context.Context) ([]taskdomain.Task, error) {
	return r.list(ctx, listConfig{
		baseQuery: `
            SELECT id, parent_task_id, title, description, status, scheduled_date, created_at, updated_at, repeat_rule
            FROM tasks
        `,
		conditions: []string{
			"(repeat_rule IS NULL OR parent_task_id IS NOT NULL)",
			"status != 'done'",
			"scheduled_date < CURRENT_DATE",
		},
		orderBy: "ORDER BY scheduled_date ASC",
	})
}

func (r *Repository) ExistsInstance(ctx context.Context, parentID int64, scheduledDate time.Time) (bool, error) {
	const query = `
		SELECT EXISTS(
			SELECT 1 FROM tasks 
			WHERE parent_task_id = $1 
			  AND scheduled_date = $2
		)`

	var exists bool
	err := r.pool.QueryRow(ctx, query, parentID, scheduledDate).Scan(&exists)
	return exists, err
}

func (r *Repository) ListWithRepeatRule(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, parent_task_id, title, description, status, scheduled_date, created_at, updated_at, repeat_rule
		FROM tasks
		WHERE repeat_rule IS NOT NULL
		ORDER BY id DESC
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []taskdomain.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}
	return tasks, rows.Err()
}

func (r *Repository) DeleteFutureInstances(ctx context.Context, parentID int64) error {
	const query = `
		DELETE FROM tasks 
		WHERE parent_task_id = $1 
		  AND scheduled_date >= CURRENT_DATE
	`
	_, err := r.pool.Exec(ctx, query, parentID)
	return err
}

func (r *Repository) DeleteSeries(ctx context.Context, taskID int64) error {
	const query = `
		DELETE FROM tasks 
		WHERE id = $1 OR parent_task_id = $1
	`

	result, err := r.pool.Exec(ctx, query, taskID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) list(ctx context.Context, cfg listConfig) ([]taskdomain.Task, error) {
	query := cfg.baseQuery

	if len(cfg.conditions) > 0 {
		query += " WHERE " + cfg.conditions[0]
		for i := 1; i < len(cfg.conditions); i++ {
			query += " AND " + cfg.conditions[i]
		}
	}

	query += " " + cfg.orderBy

	rows, err := r.pool.Query(ctx, query, cfg.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []taskdomain.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}

	return tasks, rows.Err()
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task   taskdomain.Task
		status string
	)

	if err := scanner.Scan(
		&task.ID,
		&task.ParentTaskID,
		&task.Title,
		&task.Description,
		&status,
		&task.ScheduledDate,
		&task.CreatedAt,
		&task.UpdatedAt,
		&task.RepeatRule,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)

	return &task, nil
}
