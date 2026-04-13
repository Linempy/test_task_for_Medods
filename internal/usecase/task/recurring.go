package task

import (
	"context"
	"fmt"
	"log"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type RecurringGenerator struct {
	repo   Repository
	window time.Duration
	now    func() time.Time
}

func NewRecurringGenerator(repo Repository, window time.Duration) *RecurringGenerator {
	return &RecurringGenerator{
		repo:   repo,
		window: window,
		now:    func() time.Time { return time.Now().UTC() },
	}
}

func (g *RecurringGenerator) Run(ctx context.Context) error {
	start := g.now().Add(-24 * time.Hour).Truncate(24 * time.Hour)
	end := start.Add(g.window)

	templates, err := g.repo.ListWithRepeatRule(ctx)
	if err != nil {
		return fmt.Errorf("fetch templates: %w", err)
	}

	for _, tmpl := range templates {
		dates := calculateOccurrences(tmpl.RepeatRule, start, end)
		for _, date := range dates {
			exists, err := g.repo.ExistsInstance(ctx, tmpl.ID, date)
			if err != nil || exists {
				continue
			}

			instance := &taskdomain.Task{
				ParentTaskID: &tmpl.ID,
				Title:        fmt.Sprintf("%s (%s)", tmpl.Title, date.Format("2006-01-02")),
				Description:  tmpl.Description,
				Status:       taskdomain.StatusNew,
				CreatedAt:    g.now(),
				UpdatedAt:    g.now(),
				RepeatRule:   nil,
			}

			if _, err := g.repo.Create(ctx, instance); err != nil {
				return fmt.Errorf("create instance for %d: %w", tmpl.ID, err)
			}
		}
	}

	return nil
}

func calculateOccurrences(rule *taskdomain.RepeatRule, from, to time.Time) []time.Time {
	var dates []time.Time
	loc := time.UTC
	if rule == nil {
		return nil
	}

	switch rule.RepeatType {
	case taskdomain.RepeatDaily:
		interval := *rule.Interval
		curr := from
		for curr.Before(to) {
			dates = append(dates, curr)
			curr = curr.AddDate(0, 0, interval)
		}

	case taskdomain.RepeatMonthly:
		day := *rule.DayOfMonth
		year, month, _ := from.Date()
		curr := time.Date(year, month, day, 0, 0, 0, 0, loc)
		if curr.Before(from) {
			month++
			curr = time.Date(year, month, day, 0, 0, 0, 0, loc)
		}
		for curr.Before(to) {
			if curr.Month() == month || curr.After(from) {
				dates = append(dates, curr)
			}
			month++
			y, m, _ := curr.Date()
			curr = time.Date(y, m+1, day, 0, 0, 0, 0, loc)
		}

	case taskdomain.RepeatSpecificDate:
		for _, ds := range rule.SpecificDates {
			d, err := time.Parse(time.DateOnly, ds)
			if err != nil {
				continue
			}
			d = d.In(loc)
			if !d.Before(from) && d.Before(to) {
				dates = append(dates, d)
			}
		}

	case taskdomain.RepeatParity:
		parity := *rule.Parity
		for curr := from; curr.Before(to); curr = curr.AddDate(0, 0, 1) {
			isEven := curr.Day()%2 == 0
			if (parity == "even" && isEven) || (parity == "odd" && !isEven) {
				dates = append(dates, curr)
			}
		}
	}

	return dates
}

func generateInstancesForRange(
	ctx context.Context,
	repo Repository,
	template *taskdomain.Task,
	from, to time.Time,
	nowFn func() time.Time,
) error {
	log.Printf("Generating instances for task %d, rule: %+v", template.ID, template.RepeatRule)
	dates := calculateOccurrences(template.RepeatRule, from, to)
	log.Printf("Calculated dates: %v", dates)
	for _, date := range dates {
		exists, err := repo.ExistsInstance(ctx, template.ID, date)
		if err != nil || exists {
			continue
		}

		instance := &taskdomain.Task{
			ParentTaskID:  &template.ID,
			Title:         template.Title,
			Description:   template.Description,
			Status:        taskdomain.StatusNew,
			ScheduledDate: &date,
			CreatedAt:     nowFn(),
			UpdatedAt:     nowFn(),
			RepeatRule:    nil,
		}

		if _, err := repo.Create(ctx, instance); err != nil {
			return fmt.Errorf("create instance for %d: %w", template.ID, err)
		}
	}
	return nil
}
