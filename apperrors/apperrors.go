package apperrors

import "net/http"

type ServerError struct {
	Title          string `json:"title"`
	Code           string `json:"support_code"`
	Details        string `json:"message"`
	HTTPStatusCode int    `json:"status_code"`
}

func (s ServerError) Error() string {
	return s.Details
}

var (
	InvalidRequestDataError = ServerError{
		Title:          "InvalidRequestDataError",
		Code:           "001",
		Details:        "Invalid Request data provided",
		HTTPStatusCode: http.StatusBadRequest,
	}

	TaskNotFoundError = ServerError{
		Title:          "TaskNotFoundError",
		Code:           "002",
		Details:        "Task not found",
		HTTPStatusCode: http.StatusNotFound,
	}

	TaskAlreadyExistsError = ServerError{
		Title:          "TaskAlreadyExistsError",
		Code:           "003",
		Details:        "Task with this title already exists",
		HTTPStatusCode: http.StatusConflict,
	}

	DatabaseError = ServerError{
		Title:          "DatabaseError",
		Code:           "004",
		Details:        "Database operation failed",
		HTTPStatusCode: http.StatusInternalServerError,
	}

	InvalidTaskStatusError = ServerError{
		Title:          "InvalidTaskStatusError",
		Code:           "005",
		Details:        "Invalid task status provided",
		HTTPStatusCode: http.StatusBadRequest,
	}

	DueDateRequired = ServerError{
		Title:          "DueDateRequired",
		Code:           "006",
		Details:        "Due date is required",
		HTTPStatusCode: http.StatusBadRequest,
	}

	InvalidDueDate = ServerError{
		Title:          "InvalidDueDate",
		Code:           "007",
		Details:        "Due date can not be lesser than a day.",
		HTTPStatusCode: http.StatusBadRequest,
	}

	RequiredField = ServerError{
		Title:          "RequiredField",
		Code:           "008",
		Details:        "This field is required",
		HTTPStatusCode: http.StatusBadRequest,
	}

	ParamsParsingError = ServerError{
		Title:          "ParamsParsingError",
		Code:           "009",
		Details:        "Error while parsing the query parameters",
		HTTPStatusCode: http.StatusBadRequest,
	}

	InvalidStatus = ServerError{
		Title:          "InvalidStatus",
		Code:           "010",
		Details:        "Invalid status provided",
		HTTPStatusCode: http.StatusBadRequest,
	}

	JSONUnmarshalError = ServerError{
		Title:          "JSONUnmarshalError",
		Code:           "011",
		Details:        "error while unmarshalling json",
		HTTPStatusCode: http.StatusInternalServerError,
	}

	InvalidStatusChange = ServerError{
		Title:          "InvalidStatusChange",
		Code:           "012",
		Details:        "Invalid Status change provided",
		HTTPStatusCode: http.StatusBadRequest,
	}
)
