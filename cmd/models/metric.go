package models

import (
	"encoding/json"
	"fmt"
	"time"
)

type Date struct {
	time.Time
}

// UnMarshal JSON implements json.Unmarshaler for Date.
func (d *Date) UnmarshalJSON(data []byte) error {
	//Handle nil / empty time
	s := string(data)
	if s == "" || s == `""` || s == "null" {
		d.Time = time.Time{}
		return nil
	}

	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("date: expected string, got %s: %w", data, err)
	}
	if raw == "" {
		d.Time = time.Time{}
		return nil
	}

	t, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return fmt.Errorf("date: invalid format %q, expected YYYY-MM-DD: %w", raw, err)
	}
	d.Time = t
	return nil
}

// Marshal JSON implements json.Unmarshaler for Date.
func (d Date) MarshalJSON() ([]byte, error) {
	if d.Time.IsZero() {
		return []byte(""), nil
	}
	return json.Marshal(d.Time.Format(time.DateOnly))
}

type Metric struct {
	RecordDate Date      `json:"record_date,omitempty"`
	Weight     int       `json:"weight,omitempty"`
	MuscleMass int       `json:"muscle_mass,omitempty"`
	Steps      int       `json:"steps,omitempty"`
	SleepScore int       `json:"sleep_score,omitempty"`
	CreatedAt  time.Time `json:"created_at,omitempty"`
}

func NewMetric(Weight, MuscleMass, Steps, SleepScore int) Metric {
	return Metric{
		Weight:     Weight,
		MuscleMass: MuscleMass,
		Steps:      Steps,
		SleepScore: SleepScore,
	}
}

// func (m *Metric) MetricTimeRecorded(RecordedDate time.Time) {
// 	m.RecordDate = RecordedDate
// }

func (m *Metric) MetricTimeCreated(CreatedAt time.Time) {
	m.CreatedAt = CreatedAt
}
