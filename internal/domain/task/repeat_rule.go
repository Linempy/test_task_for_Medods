package task

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type RepeatType string

const (
	RepeatDaily        RepeatType = "daily"
	RepeatMonthly      RepeatType = "monthly"
	RepeatSpecificDate RepeatType = "specific_date"
	RepeatParity       RepeatType = "parity"
)

type RepeatRule struct {
	RepeatType    RepeatType `json:"repeat_type"`
	Interval      *int       `json:"interval,omitempty"`
	DayOfMonth    *int       `json:"day_of_month,omitempty"`
	SpecificDates []string   `json:"specific_dates,omitempty"`
	Parity        *string    `json:"parity,omitempty"`
}

func (t RepeatType) ValidRepeatType() bool {
	switch t {
	case RepeatDaily, RepeatMonthly, RepeatParity, RepeatSpecificDate:
		return true
	default:
		return false
	}
}

func (r *RepeatRule) Value() (driver.Value, error) {
	if r == nil {
		return nil, nil
	}
	return json.Marshal(r)
}

func (r *RepeatRule) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("unexpected type for JSONB: %T", value)
	}

	return json.Unmarshal(bytes, r)
}
