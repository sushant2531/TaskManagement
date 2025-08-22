package services

import (
	"context"
	"task-management/dao"
	"task-management/db"
	"task-management/logging"
)

func Init() {
	Factory = &factory{}
}

type Factoryer interface {
	ForTenant() Factoryer
	GetTaskService(ctx context.Context, logger logging.Logger) TaskManagementServer
}

var Factory Factoryer

type factory struct {
	dao dao.Accessor
}

func (f *factory) ForTenant() Factoryer {
	return &factory{dao: db.Accessor}
}

func (f *factory) GetTaskService(ctx context.Context, logger logging.Logger) TaskManagementServer {
	return &taskServer{
		dao:    f.dao,
		ctx:    ctx,
		logger: logger,
	}
}
