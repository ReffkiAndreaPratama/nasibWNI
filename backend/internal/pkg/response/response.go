package response

import (
	"encoding/json"
	"net/http"
)

type Envelope struct {
	Data  any          `json:"data,omitempty"`
	Meta  *Meta        `json:"meta,omitempty"`
	Error *ErrorDetail `json:"error,omitempty"`
}

type Meta struct {
	Cursor  *string `json:"cursor"`
	HasMore bool    `json:"hasMore"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func write(w http.ResponseWriter, status int, body Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func OK(w http.ResponseWriter, data any) {
	write(w, http.StatusOK, Envelope{Data: data})
}

func OKWithMeta(w http.ResponseWriter, data any, meta Meta) {
	write(w, http.StatusOK, Envelope{Data: data, Meta: &meta})
}

func Created(w http.ResponseWriter, data any) {
	write(w, http.StatusCreated, Envelope{Data: data})
}

func Fail(w http.ResponseWriter, status int, code, message string, details ...any) {
	var d any
	if len(details) > 0 {
		d = details[0]
	}
	write(w, status, Envelope{Error: &ErrorDetail{Code: code, Message: message, Details: d}})
}
