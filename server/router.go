package server

import (
	"context"
	"net/http"
	"task-management/constants"
	"task-management/handler"
	"task-management/middlewares"

	"github.com/gorilla/mux"
)

type Router struct {
	*mux.Router
}

func NewRouter() *Router {
	return &Router{mux.NewRouter()}
}

// InitializeRouter ...
func (r *Router) InitializeRouter(ctx context.Context) {

	r.initializeMiddleware(ctx)
	r.initializeRoutes()
}

func (r *Router) initializeRoutes() {
	r.HandleFunc(constants.TaskURI, handler.CreateTaskHandler()).Name(constants.TaskAPIName).Methods(http.MethodPost)
	r.HandleFunc(constants.TaskByIDURI, handler.UpdateTaskHandler()).Name(constants.TaskByIDAPIName).Methods(http.MethodPut)
	r.HandleFunc(constants.TaskByIDURI, handler.DeleteTaskHandler()).Name(constants.TaskByIDAPIName).Methods(http.MethodDelete)
	r.HandleFunc(constants.TaskURI, handler.ListTaskHandler()).Name(constants.TaskAPIName).Methods(http.MethodGet)
	r.HandleFunc(constants.TaskByIDURI, handler.GetTaskHandler()).Name(constants.TaskByIDAPIName).Methods(http.MethodGet)
}

func (r *Router) initializeMiddleware(ctx context.Context) {
	metaMiddleware := &middlewares.RequestMetaMiddleware{}
	r.Use(metaMiddleware.Middleware)
}
