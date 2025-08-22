package constants

import (
	"encoding/json"
	"strings"
	"task-management/apperrors"
)

type TaskStatus int

const (
	TaskStatusTODO TaskStatus = iota
	TaskStatusInProgress
	TaskStatusDone
)

var TaskTypeName = map[TaskStatus]string{
	TaskStatusTODO:       "to do",
	TaskStatusInProgress: "in progress",
	TaskStatusDone:       "done",
}

var TaskTypeValue = map[string]TaskStatus{
	"to do":       TaskStatusTODO,
	"in progress": TaskStatusInProgress,
	"done":        TaskStatusDone,
}

func (ts TaskStatus) String() string {
	return TaskTypeName[ts]
}

func (ts TaskStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(ts.String())
}

func (ts *TaskStatus) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	status, ok := TaskTypeValue[strings.ToLower(value)]
	if !ok {
		return &apperrors.InvalidStatus
	}
	*ts = status
	return nil
}
