package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type Timestamp struct {
	time.Time
}

func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return json.Marshal(0)
	}
	return json.Marshal(t.Time.Unix())
}

func (t *Timestamp) UnmarshalJSON(data []byte) error {
	var i int64
	if err := json.Unmarshal(data, &i); err != nil {
		return err
	}
	t.Time = time.Unix(i, 0)
	return nil
}

type Tasks struct {
	gorm.Model
	Title       *string   `json:"title" gorm:"not null;uniqueIndex:idx_tasks_title"`
	Description *string   `json:"description"`
	DueDate     time.Time `json:"due_date" gorm:"not null"`
	Status      *string   `json:"status" gorm:"not null"`
}
