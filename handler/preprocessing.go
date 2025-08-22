package handler

import (
	"context"
	"encoding/json"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"task-management/apperrors"
	"task-management/constants"
	"task-management/services"

	"github.com/go-playground/validator/v10"
)

func UnmarshalJsonRequest(request *http.Request, requestStruct interface{}) error {
	reqData, err := ioutil.ReadAll(request.Body)
	if err != nil {
		log.Println("Unable to unmarshal JSON request due to error: ", err.Error(), ". This is likely because it could not be read.")
		return err
	}

	return json.Unmarshal(reqData, requestStruct)
}

func RequestContextPreprocessing(writer http.ResponseWriter, ctx context.Context) (*RequestMeta, error) {
	meta, ok := ctx.Value(constants.Meta).(*RequestMeta)
	if !ok {
		log.Println("error while getting request meta from context")
	}
	return meta, nil
}

func RequestPreProcessing(writer http.ResponseWriter, request *http.Request, requestStruct interface{}) (*RequestMeta, error) {
	ctx := request.Context()
	meta, err := RequestContextPreprocessing(writer, ctx)
	if err != nil {
		log.Println("Unable to get request meta from context due to error: ", err)
		return nil, err
	}

	err = RequestPayloadPreProcessing(writer, request, requestStruct, meta, ctx)
	if err != nil {
		log.Println("Unable to get request payload due to error: ", err)
		return nil, err
	}

	return meta, nil
}

func RequestPayloadPreProcessing(writer http.ResponseWriter, request *http.Request, requestStruct interface{}, meta *RequestMeta, ctx context.Context) error {
	var logger = meta.Logger
	sErr := UnmarshalJsonRequest(request, requestStruct)
	if sErr != nil {
		body, _ := io.ReadAll(request.Body)
		logger.WithError(sErr).Error("Invalid request to parse payload to JSON. Original data: ", string(body))
		if _, ok := sErr.(*apperrors.ServerError); !ok {
			WriteErrorToResponse(writer, &apperrors.InvalidRequestDataError, logger, ctx)
			return &apperrors.InvalidRequestDataError
		}
		WriteErrorToResponse(writer, sErr.(*apperrors.ServerError), logger, ctx)
		return sErr
	}

	err := services.Validator.Struct(requestStruct)
	if err != nil {
		validationErrors, ok := err.(validator.ValidationErrors)
		if !ok {
			logger.Warn("not a valid validation error")
		}
		WriteValidationErrorsToResponseV2(writer, validationErrors, meta)
		return &apperrors.InvalidRequestDataError
	}

	return nil
}
