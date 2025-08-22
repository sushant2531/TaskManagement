package middlewares

import (
	"context"
	"net/http"
	"task-management/constants"
	"task-management/handler"
	"task-management/logging"

	"github.com/google/uuid"
)

type RequestMetaMiddleware struct{}

func (r *RequestMetaMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		r.ServeHTTP(writer, request, next.ServeHTTP)
	})
}

func (r *RequestMetaMiddleware) ServeHTTP(writer http.ResponseWriter, request *http.Request, next http.HandlerFunc) {
	ctx := request.Context()
	meta := &handler.RequestMeta{}
	requestID := request.Header.Get("X-Request-ID")
	if requestID == "" {
		requestID = uuid.New().String()
	}

	meta.Logger = logging.NewLogger(requestID)
	meta.RequestID = requestID
	ctx = context.WithValue(ctx, constants.Meta, meta)
	next.ServeHTTP(writer, request.WithContext(ctx))
}
