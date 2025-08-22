package constants

import "time"

const (
	DatabaseTimeout       = 10 * time.Second
	ServerShutdownTimeout = 30 * time.Second
	DecimalBase           = 10
	Int64Bits             = 64
	DefaultPage           = 1
	DefaultPageSize       = 10
	PageQueryParam        = "page"
	PageSizeQueryParam    = "page_size"
)

const (
	URLPrefix   = "/api/v1/"
	TaskURI     = URLPrefix + "tasks/"
	TaskAPIName = "ListCreateTaskAPI"

	TaskByIDURI     = URLPrefix + "tasks/{task_id}/"
	TaskByIDAPIName = "GetPutDeleteTaskAPI"
)

type ContextKey string

var (
	Meta      ContextKey = "meta"
	RequestID ContextKey = "requestID"
)
