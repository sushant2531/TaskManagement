package dao

import (
	"context"
	"task-management/constants"
	"task-management/logging"

	"gorm.io/gorm"
)

type Accessor interface {
	ForTenant() Accessor
	GetTaskAccessor(ctx context.Context, logger logging.Logger) Task
}

type acc struct {
	postgres PostgresAdapter
}

type PostgresAdapter struct {
	GormDB *gorm.DB
}

func GetAccessor(db *gorm.DB) Accessor {
	return &acc{
		postgres: PostgresAdapter{
			GormDB: db,
		},
	}
}

func (a *acc) ForTenant() Accessor {
	return a
}

func (a *acc) GetTaskAccessor(ctx context.Context, logger logging.Logger) Task {
	a.postgres.GormDB = a.postgres.GormDB.WithContext(ctx)
	return &task{*a, ctx, logger}
}

func (adp *PostgresAdapter) PaginateQuery(page int, limit int) *gorm.DB {
	offset := page

	if offset < 0 {
		offset = constants.DefaultPage
	}
	if limit <= 0 {
		limit = constants.DefaultPageSize
	}
	return adp.GormDB.Offset((offset - 1) * limit).Limit(limit)
}
