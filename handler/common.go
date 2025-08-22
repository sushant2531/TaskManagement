package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"task-management/apperrors"
	"task-management/constants"
	"task-management/logging"
	"task-management/services"
	"time"

	"github.com/go-playground/validator/v10"
	log "github.com/sirupsen/logrus"
)

type RequestMeta struct {
	RequestID string
	Logger    logging.Logger
}

type Errors struct {
	Server *apperrors.ServerError `json:"server"`
	Client map[string]interface{} `json:"client"`
}

type ErrorResponse struct {
	StatusCode int     `json:"status_code"`
	Timestamp  int64   `json:"timestamp"`
	Errors     *Errors `json:"errors"`
	RequestID  string  `json:"txn_id"`
}

func WriteErrorToResponse(w http.ResponseWriter, sErr *apperrors.ServerError, logger logging.Logger, ctx context.Context) {
	if logger == nil {
		logger = logging.NewLogger()
	}
	logger.WithError(sErr).Error()
	requestID, ok := ctx.Value(constants.RequestID).(string)
	if !ok {
		logger.Error("request id is not found")
	}
	resp := &ErrorResponse{StatusCode: sErr.HTTPStatusCode, Timestamp: time.Now().Unix(), Errors: &Errors{Server: sErr}, RequestID: requestID}
	respBytes, jsonErr := json.Marshal(resp)
	if jsonErr != nil {
		logger.WithError(sErr).Error()
		w.WriteHeader(http.StatusInternalServerError)
		_, err := w.Write([]byte(jsonErr.Error()))
		if err != nil {
			log.Println(err.Error())
		}
		return
	}
	logger.Info("wrote to response successfully")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(sErr.HTTPStatusCode)
	_, err := w.Write(respBytes)
	if err != nil {
		log.Println(err.Error())
	}
}

func WriteValidationErrorsToResponseV2(w http.ResponseWriter, errs validator.ValidationErrors, meta *RequestMeta) {
	resp := &ErrorResponse{
		StatusCode: http.StatusBadRequest,
		Timestamp:  time.Now().Unix(),
		Errors:     &Errors{Client: map[string]interface{}{}},
		RequestID:  meta.RequestID,
	}
	var updateDetails = func(err *apperrors.ServerError, params []string) {
		var args []interface{}
		for _, val := range params {
			if val != "" {
				args = append(args, val)
			}
		}
		err.Details = fmt.Sprintf(err.Details, args...)
	}
	for _, validationError := range errs {
		appError := services.ValidationErrors[validationError.Tag()]
		updateDetails(&appError, strings.Split(validationError.Param(), ","))
		resp.Errors.Client[validationError.Field()] = appError
	}
	respBytes, e := json.Marshal(resp)
	if e != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_, err := w.Write([]byte(e.Error()))
		if err != nil {
			log.Println(err.Error())
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_, err := w.Write(respBytes)
	if err != nil {
		log.Println(err.Error())
	}
}

// RespondJSON makes the response with payload as json format
func RespondJSON(w http.ResponseWriter, status int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		log.Println(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		_, err = w.Write([]byte(err.Error()))
		if err != nil {
			log.Println(err.Error())
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(response)
	if err != nil {
		log.Println(err.Error())
	}
}
