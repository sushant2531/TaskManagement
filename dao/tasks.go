package dao

import (
	"context"
	"errors"
	"task-management/apperrors"
	"task-management/logging"
	"task-management/models"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const uniqueConstraintErrorCode = "23505"

type Task interface {
	Create(task *models.Tasks) *apperrors.ServerError
	GetByID(id string) (*models.Tasks, *apperrors.ServerError)
	GetAll(status *string, limit, offset int) ([]models.Tasks, int64, *apperrors.ServerError)
	Update(task *models.Tasks) *apperrors.ServerError
	Delete(id string) *apperrors.ServerError
	GetByTitle(title string) (*models.Tasks, *apperrors.ServerError)
	ListTasks(page, pageSize int, conditions []clause.Expression) (users []*models.Tasks, count int64, err *apperrors.ServerError)
}

type task struct {
	acc
	ctx    context.Context
	logger logging.Logger
}

func (t *task) Create(task *models.Tasks) *apperrors.ServerError {
	err := t.postgres.GormDB.Create(task).Error
	if err != nil {
		var psqlErr *pgconn.PgError
		if errors.As(err, &psqlErr) && psqlErr.Code == uniqueConstraintErrorCode {
			return &apperrors.TaskAlreadyExistsError
		}

		return &apperrors.DatabaseError
	}
	return nil
}

func (t *task) GetByID(id string) (*models.Tasks, *apperrors.ServerError) {
	var taskObj = models.Tasks{}
	if err := t.postgres.GormDB.First(&taskObj, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &apperrors.TaskNotFoundError
		}
		t.logger.WithError(err).Error("Failed to get task by ID")
		return nil, &apperrors.DatabaseError
	}
	return &taskObj, nil
}

func (t *task) GetAll(status *string, limit, offset int) ([]models.Tasks, int64, *apperrors.ServerError) {
	var tasks []models.Tasks
	var total int64

	query := t.postgres.GormDB.Model(&models.Tasks{})

	if status != nil {
		query = query.Where("status = ?", *status)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		t.logger.WithError(err).Error("Failed to count tasks")
		return nil, 0, &apperrors.DatabaseError
	}

	// Get tasks with pagination
	if err := query.Limit(limit).Offset(offset).Find(&tasks).Error; err != nil {
		t.logger.WithError(err).Error("Failed to get tasks")
		return nil, 0, &apperrors.DatabaseError
	}

	return tasks, total, nil
}

func (t *task) Update(task *models.Tasks) *apperrors.ServerError {
	err := t.postgres.GormDB.Updates(task).Error
	if err != nil {
		var psqlErr *pgconn.PgError
		if errors.As(err, &psqlErr) && psqlErr.Code == uniqueConstraintErrorCode {
			return &apperrors.TaskAlreadyExistsError
		}

		return &apperrors.DatabaseError
	}
	return nil
}

func (t *task) Delete(id string) *apperrors.ServerError {
	if err := t.postgres.GormDB.Delete(&models.Tasks{}, "id = ?", id).Error; err != nil {
		t.logger.WithError(err).Error("Failed to delete task")
		return &apperrors.DatabaseError
	}
	return nil
}

func (t *task) GetByTitle(title string) (*models.Tasks, *apperrors.ServerError) {
	var task models.Tasks
	if err := t.postgres.GormDB.Where("title = ?", title).First(&task).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		t.logger.WithError(err).Error("Failed to get task by title")
		return nil, &apperrors.DatabaseError
	}
	return &task, nil
}

func (t *task) ListTasks(page, pageSize int, conditions []clause.Expression) (tasks []*models.Tasks, count int64, err *apperrors.ServerError) {
	t.logger.Info("listing tasks")
	qs := t.postgres.PaginateQuery(page, pageSize)
	res := qs.Model(&models.Tasks{}).Clauses(conditions...).Find(&tasks)
	if res.Error != nil {
		return nil, 0, &apperrors.DatabaseError
	}

	if t.postgres.GormDB.Model(&models.Tasks{}).Clauses(conditions...).Count(&count).Error != nil {
		return tasks, 0, &apperrors.DatabaseError
	}

	return tasks, count, nil
}
