package task

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

const (
	DAYS_GENERATE = 30
	HOURS_IN_DAY  = 24
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:         normalized.Title,
		ScheduledDate: nil,
		Description:   normalized.Description,
		Status:        normalized.Status,
		RepeatRule:    normalized.RepeatRule,
	}

	if normalized.RepeatRule == nil {
		model.ScheduledDate = normalized.ScheduledDate
	}

	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	if created.RepeatRule != nil {
		if created.RepeatRule.RepeatType == taskdomain.RepeatSpecificDate {
			if err := s.generateSpecificDateInstances(ctx, created); err != nil {
				log.Printf("Failed to generate specific date instances for task %d: %v", created.ID, err)
			}
		} else {
			start := now.Truncate(HOURS_IN_DAY * time.Hour)
			end := start.Add(DAYS_GENERATE * HOURS_IN_DAY * time.Hour)
			if err := generateInstancesForRange(ctx, s.repo, created, start, end, s.now); err != nil {
				log.Printf("Failed to generate recurring instances for task %d: %v", created.ID, err)
			}
		}
	}

	return created, nil
}

func (s *Service) generateSpecificDateInstances(ctx context.Context, template *taskdomain.Task) error {
	for _, dateStr := range template.RepeatRule.SpecificDates {
		date, err := time.Parse(time.DateOnly, dateStr)
		if err != nil {
			continue
		}

		exists, err := s.repo.ExistsInstance(ctx, template.ID, date)
		if err != nil || exists {
			continue
		}

		instance := &taskdomain.Task{
			ParentTaskID:  &template.ID,
			Title:         template.Title,
			ScheduledDate: &date,
			Description:   template.Description,
			Status:        taskdomain.StatusNew,
			CreatedAt:     s.now(),
			UpdatedAt:     s.now(),
			RepeatRule:    nil,
		}

		if _, err := s.repo.Create(ctx, instance); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	ruleChanged := isRepeatRuleChanged(existing.RepeatRule, normalized.RepeatRule)

	if ruleChanged {
		if existing.ParentTaskID != nil {
			return nil, fmt.Errorf("%w: repeat rule can only be changed on the parent task", ErrInvalidInput)
		}

		if err := s.repo.DeleteFutureInstances(ctx, id); err != nil {
			return nil, fmt.Errorf("cleanup future instances: %w", err)
		}

		if normalized.RepeatRule != nil {
			now := s.now()
			start := now.Truncate(HOURS_IN_DAY * time.Hour)
			end := start.Add(DAYS_GENERATE * HOURS_IN_DAY * time.Hour)

			template := &taskdomain.Task{
				ID:            existing.ID,
				Title:         existing.Title,
				ScheduledDate: nil,
				Description:   existing.Description,
				RepeatRule:    normalized.RepeatRule,
				Status:        existing.Status,
			}

			if err := generateInstancesForRange(ctx, s.repo, template, start, end, s.now); err != nil {
				return nil, fmt.Errorf("regeneration failed: %w", err)
			}
		}
	}

	isTemplate := normalized.RepeatRule != nil && existing.ParentTaskID == nil

	scheduledAt := normalized.ScheduledDate
	if isTemplate {
		scheduledAt = nil
	}

	model := &taskdomain.Task{
		ID:            id,
		ParentTaskID:  existing.ParentTaskID,
		Title:         normalized.Title,
		ScheduledDate: scheduledAt,
		Description:   normalized.Description,
		Status:        normalized.Status,
		RepeatRule:    normalized.RepeatRule,
		CreatedAt:     existing.CreatedAt,
		UpdatedAt:     s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) DeleteSeries(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	targetID := id
	if task.ParentTaskID != nil {
		targetID = *task.ParentTaskID
	}

	return s.repo.DeleteSeries(ctx, targetID)
}

func (s *Service) List(ctx context.Context, filter taskdomain.TaskFilter) ([]taskdomain.Task, error) {
	switch filter {
	case taskdomain.FilterAll:
		return s.repo.ListAll(ctx)
	case taskdomain.FilterActive:
		return s.repo.ListActive(ctx)
	case taskdomain.FilterTemplates:
		return s.repo.ListTemplates(ctx)
	case taskdomain.FilterToday:
		return s.repo.ListToday(ctx)
	case taskdomain.FilterUpcoming:
		return s.repo.ListUpcoming(ctx)
	case taskdomain.FilterUnscheduled:
		return s.repo.ListUnscheduled(ctx)
	case taskdomain.FilterOverdue:
		return s.repo.ListOverdue(ctx)
	default:
		return s.repo.ListActive(ctx)
	}
}

func isRepeatRuleChanged(old, new *taskdomain.RepeatRule) bool {
	if old == nil && new == nil {
		return false
	}
	if old == nil || new == nil {
		return true
	}
	if old.RepeatType != new.RepeatType {
		return true
	}

	switch old.RepeatType {
	case taskdomain.RepeatDaily:
		return !intPtrEqual(old.Interval, new.Interval)
	case taskdomain.RepeatMonthly:
		return !intPtrEqual(old.DayOfMonth, new.DayOfMonth)
	case taskdomain.RepeatSpecificDate:
		return !stringSliceEqual(old.SpecificDates, new.SpecificDates)
	case taskdomain.RepeatParity:
		return !stringPtrEqual(old.Parity, new.Parity)
	default:
		return false
	}
}

func intPtrEqual(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func stringPtrEqual(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func stringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.RepeatRule == nil {
		if err := validateScheduleAt(input.ScheduledDate); err != nil {
			return CreateInput{}, err
		}
	} else {
		input.ScheduledDate = nil
	}

	if err := validateRepeatRule(input.RepeatRule); err != nil {
		return CreateInput{}, err
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if err := validateScheduleAt(input.ScheduledDate); err != nil {
		return UpdateInput{}, err
	}

	if err := validateRepeatRule(input.RepeatRule); err != nil {
		return UpdateInput{}, err
	}

	return input, nil
}

func validateScheduleAt(date *time.Time) error {
	if date != nil && date.Before(time.Now()) {
		return fmt.Errorf("%w: scheduled_date cannot be in the past", ErrInvalidInput)
	}
	return nil
}

func validateRepeatRule(rule *taskdomain.RepeatRule) error {
	const (
		MIN_DAY_NUMBER = 1
		MAX_DAY_NUMBER = 30
	)

	if rule == nil {
		return nil
	}

	nonNilCount := 0
	if rule.Interval != nil {
		nonNilCount++
	}
	if rule.DayOfMonth != nil {
		nonNilCount++
	}
	if len(rule.SpecificDates) > 0 {
		nonNilCount++
	}
	if rule.Parity != nil {
		nonNilCount++
	}

	if nonNilCount == 0 {
		return fmt.Errorf("%w: repeat rule must have at least one parameter", ErrInvalidInput)
	}
	if nonNilCount > 1 {
		return fmt.Errorf("%w: only one repeat parameter allowed for type %s", ErrInvalidInput, rule.RepeatType)
	}

	switch rule.RepeatType {
	case taskdomain.RepeatDaily:
		if rule.Interval == nil || *rule.Interval <= 0 {
			return fmt.Errorf("%w: interval is required and must be > 0 for daily repeat", ErrInvalidInput)
		}
	case taskdomain.RepeatMonthly:
		if rule.DayOfMonth == nil || *rule.DayOfMonth < MIN_DAY_NUMBER || *rule.DayOfMonth > MAX_DAY_NUMBER {
			return fmt.Errorf("%w: day_of_month must be between %d and %d", ErrInvalidInput, MIN_DAY_NUMBER, MAX_DAY_NUMBER)
		}
	case taskdomain.RepeatSpecificDate:
		if len(rule.SpecificDates) == 0 {
			return fmt.Errorf("%w: specific_dates must not be empty", ErrInvalidInput)
		}

		now := time.Now()
		for _, dateStr := range rule.SpecificDates {
			parsedDate, err := time.Parse(time.DateOnly, dateStr)
			if err != nil {
				return fmt.Errorf("%w: invalid date format '%s' (expected YYYY-MM-DD)", ErrInvalidInput, dateStr)
			}

			today := now.Truncate(24 * time.Hour)
			if parsedDate.Before(today) {
				return fmt.Errorf("%w: specific_dates cannot be in the past", ErrInvalidInput)
			}
		}

	case taskdomain.RepeatParity:
		if rule.Parity == nil || (*rule.Parity != "odd" && *rule.Parity != "even") {
			return fmt.Errorf("%w: parity must be 'odd' or 'even'", ErrInvalidInput)
		}
	default:
		return fmt.Errorf("%w: unsupported repeat_type", ErrInvalidInput)
	}
	return nil
}
