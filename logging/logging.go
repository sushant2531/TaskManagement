package logging

import (
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

type Logger interface {
	log.FieldLogger
}

type logger struct {
	*log.Entry
	RequestID string
}

func NewLogger(args ...string) Logger {
	requestID := uuid.New().String()
	if len(args) > 0 {
		requestID = args[0]
	}
	l := &logger{Entry: log.WithField("request_id", requestID), RequestID: requestID}
	return l
}
