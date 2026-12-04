package test

import (
	"net/http"
	"time"
)

type streamWriter struct {
	header    http.Header
	status    int
	flushErr  error
	deadlines []time.Time
}

func (writer *streamWriter) Header() http.Header {
	if writer.header == nil {
		writer.header = make(http.Header)
	}
	return writer.header
}

func (writer *streamWriter) Write(body []byte) (int, error) {
	if writer.status == 0 {
		writer.WriteHeader(http.StatusOK)
	}
	return len(body), nil
}

func (writer *streamWriter) WriteHeader(status int) {
	if writer.status == 0 {
		writer.status = status
	}
}

func (writer *streamWriter) Flush() {}

func (writer *streamWriter) FlushError() error {
	return writer.flushErr
}

func (writer *streamWriter) SetWriteDeadline(deadline time.Time) error {
	writer.deadlines = append(writer.deadlines, deadline)
	return nil
}
