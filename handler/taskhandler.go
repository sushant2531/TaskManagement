package handler

import (
	"net/http"
	"strconv"
	"task-management/constants"
	"task-management/services"

	"github.com/gorilla/mux"
)

func CreateTaskHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		ctx := request.Context()
		var requestStruct = &services.TaskCreateRequest{}
		meta, err := RequestPreProcessing(writer, request, requestStruct)
		if err != nil {
			return
		}
		service := services.Factory.ForTenant().GetTaskService(ctx, meta.Logger)
		var responseStruct *services.TaskResponse
		responseStruct, sErr := service.CreateTask(requestStruct)
		if sErr != nil {
			meta.Logger.WithError(sErr).Error("Failed to create task")
			WriteErrorToResponse(writer, sErr, meta.Logger, ctx)
			return
		}
		RespondJSON(writer, http.StatusCreated, responseStruct)
	}
}

func ListTaskHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		ctx := request.Context()
		meta, err := RequestContextPreprocessing(writer, ctx)
		if err != nil {
			return
		}

		pageValue := request.URL.Query().Get("page")
		pageSizeValue := request.URL.Query().Get("page_size")
		page, err := strconv.Atoi(pageValue)
		if err != nil {
			meta.Logger.Info("page number not provided")
			page = constants.DefaultPage
		}
		pageSize, err := strconv.Atoi(pageSizeValue)
		if err != nil {
			meta.Logger.Info("page size not provided")
			pageSize = constants.DefaultPageSize
		}

		var requestStruct = &services.TaskListRequest{
			Page:     page,
			PageSize: pageSize,
		}
		service := services.Factory.ForTenant().GetTaskService(ctx, meta.Logger)
		var responseStruct *services.TaskListResponse
		responseStruct, sErr := service.ListTasks(request, requestStruct)
		if sErr != nil {
			meta.Logger.WithError(sErr).Error("Failed to list task")
			WriteErrorToResponse(writer, sErr, meta.Logger, ctx)
			return
		}
		RespondJSON(writer, http.StatusOK, responseStruct)
	}
}

func DeleteTaskHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		ctx := request.Context()
		meta, err := RequestContextPreprocessing(writer, ctx)
		if err != nil {
			return
		}

		var requestStruct = services.TaskUpdateRequest{}
		if taskID, ok := mux.Vars(request)["task_id"]; ok {
			requestStruct.ID = taskID
		}

		service := services.Factory.ForTenant().GetTaskService(ctx, meta.Logger)
		responseStruct, sErr := service.DeleteTask(&requestStruct)
		if sErr != nil {
			meta.Logger.WithError(sErr).Error("Failed to delete task")
			WriteErrorToResponse(writer, sErr, meta.Logger, ctx)
			return
		}
		RespondJSON(writer, http.StatusOK, responseStruct)
	}
}

func GetTaskHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		ctx := request.Context()
		meta, err := RequestContextPreprocessing(writer, ctx)
		if err != nil {
			return
		}

		var requestStruct = services.TaskUpdateRequest{}
		if taskID, ok := mux.Vars(request)["task_id"]; ok {
			requestStruct.ID = taskID
		}

		service := services.Factory.ForTenant().GetTaskService(ctx, meta.Logger)
		responseStruct, sErr := service.GetTask(&requestStruct)
		if sErr != nil {
			meta.Logger.WithError(sErr).Error("Failed to get task")
			WriteErrorToResponse(writer, sErr, meta.Logger, ctx)
			return
		}
		RespondJSON(writer, http.StatusOK, responseStruct)
	}
}

func UpdateTaskHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		ctx := request.Context()
		var requestStruct = &services.TaskUpdateRequest{}
		meta, err := RequestPreProcessing(writer, request, requestStruct)
		if err != nil {
			return
		}

		if taskID, ok := mux.Vars(request)["task_id"]; ok {
			requestStruct.ID = taskID
		}

		var responseStruct *services.TaskResponse
		service := services.Factory.ForTenant().GetTaskService(ctx, meta.Logger)
		responseStruct, sErr := service.UpdateTask(requestStruct)
		if sErr != nil {
			meta.Logger.WithError(sErr).Error("Failed to update task")
			WriteErrorToResponse(writer, sErr, meta.Logger, ctx)
			return
		}
		RespondJSON(writer, http.StatusOK, responseStruct)
	}
}
