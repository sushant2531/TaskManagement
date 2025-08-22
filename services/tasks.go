package services

import (
	"context"
	"net/http"
	"net/url"
	"task-management/apperrors"
	"task-management/config"
	"task-management/constants"
	"task-management/dao"
	"task-management/logging"
	"task-management/models"
	"task-management/utils"
	"time"

	"github.com/spf13/viper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TaskManagementServer interface {
	CreateTask(task *TaskCreateRequest) (*TaskResponse, *apperrors.ServerError)
	ListTasks(request *http.Request, req *TaskListRequest) (*TaskListResponse, *apperrors.ServerError)
	DeleteTask(req *TaskUpdateRequest) (*TaskResponse, *apperrors.ServerError)
	GetTask(req *TaskUpdateRequest) (*Task, *apperrors.ServerError)
	UpdateTask(req *TaskUpdateRequest) (*TaskResponse, *apperrors.ServerError)
}

type taskServer struct {
	dao    dao.Accessor
	ctx    context.Context
	logger logging.Logger
}

func getTaskListConditions(queryParams url.Values, logger logging.Logger) ([]clause.Expression, error) {
	q := utils.Query{
		Filters: []utils.Filter{
			{FilterParam: "status", ModelField: "status"},
		},
		DateRangeFields:  []utils.Filter{{FilterParam: "created_at", ModelField: "created_at"}, {FilterParam: "updated_at", ModelField: "updated_at"}},
		EpochRangeFields: []utils.Filter{{FilterParam: "due_date", ModelField: "due_date"}},
		SortFields:       map[string]string{"created_at": "created_at", "title": "title", "updated_at": "updated_at", "due_date": "due_date"},
		SearchFields:     []string{"title"},
	}

	params := utils.QueryParams(queryParams)
	conditions, err := params.Decode(q)
	if err != nil {
		logger.WithError(err).Error("failed to fetch list of filters for users")
		return nil, err
	}
	return conditions, nil
}

func (t *taskServer) CreateTask(req *TaskCreateRequest) (*TaskResponse, *apperrors.ServerError) {
	if req.DueDate.IsZero() || (req.DueDate.Unix()+viper.GetInt64(config.DueDate) < time.Now().Unix()) {
		return nil, &apperrors.InvalidDueDate
	}

	task := models.Tasks{
		Title:       req.Title,
		Description: req.Description,
		DueDate:     req.DueDate.Time,
		Status:      utils.StringToPointer(req.Status.String()),
	}

	taskAccessor := t.dao.GetTaskAccessor(t.ctx, t.logger)
	if err := taskAccessor.Create(&task); err != nil {
		return nil, err
	}

	return &TaskResponse{
		Details: "Task created successfully",
	}, nil
}

func (t *taskServer) ListTasks(request *http.Request, req *TaskListRequest) (*TaskListResponse, *apperrors.ServerError) {
	conditions, err := getTaskListConditions(request.URL.Query(), t.logger)
	if err != nil {
		t.logger.WithError(err).Error("failed to fetch list of filters for users")
		return nil, &apperrors.ParamsParsingError
	}

	taskAccessor := t.dao.GetTaskAccessor(t.ctx, t.logger)
	tasks, count, sErr := taskAccessor.ListTasks(req.Page, req.PageSize, conditions)
	if sErr != nil {
		t.logger.WithError(err).Error("failed to fetch tasks list")
		return nil, sErr
	}

	var taskResponses = make([]Task, 0)
	for _, task := range tasks {
		status := constants.TaskTypeValue[*task.Status]
		var taskResponse = Task{
			ID:          task.ID,
			CreatedAt:   models.Timestamp{Time: task.CreatedAt},
			UpdatedAt:   models.Timestamp{Time: task.UpdatedAt},
			Title:       task.Title,
			Description: task.Description,
			DueDate:     models.Timestamp{Time: task.DueDate},
			Status:      &status,
		}
		taskResponses = append(taskResponses, taskResponse)
	}

	next, previous := utils.GetNextAndPreviousString(request.URL, req.Page, req.PageSize, count)

	return &TaskListResponse{
		Tasks:    taskResponses,
		Next:     next,
		Previous: previous,
		PageSize: req.PageSize,
		Total:    count,
	}, nil
}

func (t *taskServer) DeleteTask(req *TaskUpdateRequest) (*TaskResponse, *apperrors.ServerError) {
	taskAccessor := t.dao.GetTaskAccessor(t.ctx, t.logger)
	if err := taskAccessor.Delete(req.ID); err != nil {
		return nil, err
	}

	return &TaskResponse{
		Details: "Task deleted successfully",
	}, nil
}

func (t *taskServer) GetTask(req *TaskUpdateRequest) (*Task, *apperrors.ServerError) {
	taskAccessor := t.dao.GetTaskAccessor(t.ctx, t.logger)
	task, sErr := taskAccessor.GetByID(req.ID)
	if sErr != nil {
		return nil, sErr
	}

	status := constants.TaskTypeValue[*task.Status]
	return &Task{
		ID:          task.ID,
		CreatedAt:   models.Timestamp{Time: task.CreatedAt},
		UpdatedAt:   models.Timestamp{Time: task.UpdatedAt},
		Title:       task.Title,
		Description: task.Description,
		DueDate:     models.Timestamp{Time: task.DueDate},
		Status:      &status,
	}, nil

}

var allowedTransitions = map[constants.TaskStatus][]constants.TaskStatus{
	constants.TaskStatusTODO:       {constants.TaskStatusInProgress},
	constants.TaskStatusInProgress: {constants.TaskStatusDone, constants.TaskStatusTODO},
	constants.TaskStatusDone:       {constants.TaskStatusTODO},
}

func validateStatusUpdate(req *TaskUpdateRequest, task *models.Tasks) *apperrors.ServerError {
	status := constants.TaskTypeValue[*task.Status]
	newStatus := *req.Status

	if status == newStatus {
		return nil
	}
	for _, allowed := range allowedTransitions[status] {
		if newStatus == allowed {
			return nil
		}
	}

	return &apperrors.InvalidStatusChange
}
func (t *taskServer) UpdateTask(req *TaskUpdateRequest) (*TaskResponse, *apperrors.ServerError) {
	if req.DueDate.IsZero() || (req.DueDate.Unix()+viper.GetInt64(config.DueDate) < time.Now().Unix()) {
		return nil, &apperrors.InvalidDueDate
	}

	taskAccessor := t.dao.GetTaskAccessor(t.ctx, t.logger)
	task, sErr := taskAccessor.GetByID(req.ID)
	if sErr != nil {
		return nil, sErr
	}

	sErr = validateStatusUpdate(req, task)
	if sErr != nil {
		return nil, sErr
	}

	task = &models.Tasks{
		Model: gorm.Model{
			ID: task.ID,
		},
		Title:       req.Title,
		Description: req.Description,
		DueDate:     req.DueDate.Time,
		Status:      utils.StringToPointer(req.Status.String()),
	}

	sErr = taskAccessor.Update(task)
	if sErr != nil {
		return nil, sErr
	}
	return &TaskResponse{Details: "Task updated successfully"}, nil
}
