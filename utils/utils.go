package utils

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"task-management/constants"
	"task-management/logging"
)

func ModelToProto(source, target interface{}, logger logging.Logger) {
	data, err := json.Marshal(source)
	if err != nil {
		logger.WithError(err).Error("Error while performing JSON Marshalling")
	}
	err = json.Unmarshal(data, &target)
	if err != nil {
		logger.WithError(err).Error("Error while performing JSON UnMarshalling")
	}
}

func StringToPointer(value string) *string {
	return &value
}

func GetNextAndPreviousString(url *url.URL, page int, pageSize int, total int64) (*string, *string) {
	var (
		next, previous *string
		queryParams    = url.Query()
		urlPath        = strings.TrimPrefix(url.Path, constants.URLPrefix+"/")
	)

	if _, ok := queryParams[constants.PageSizeQueryParam]; !ok {
		queryParams[constants.PageSizeQueryParam] = []string{strconv.Itoa(int(pageSize))}
	}

	if ((page - 1) * pageSize) >= pageSize {
		var prevPage = strconv.Itoa(int(math.Min(float64(page-1), math.Ceil(float64(total)/float64(pageSize)))))
		queryParams[constants.PageQueryParam] = []string{prevPage}
		previous = StringToPointer(fmt.Sprintf("%s?%s", urlPath, queryParams.Encode()))
	}

	if total > int64(page*pageSize) {
		queryParams[constants.PageQueryParam] = []string{strconv.Itoa(int(page) + 1)}
		next = StringToPointer(fmt.Sprintf("%s?%s", urlPath, queryParams.Encode()))
	}

	return next, previous
}
