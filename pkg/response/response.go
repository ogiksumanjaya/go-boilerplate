package response

import (
	"encoding/json"
	"net/http"
)

// Envelope is the standard API response wrapper.
type Envelope struct {
	Success bool       `json:"success"`
	Message string     `json:"message,omitempty"`
	Data    any        `json:"data,omitempty"`
	Error   *ErrorBody `json:"error,omitempty"`
	Meta    *Meta      `json:"meta,omitempty"`
}

// ErrorBody contains structured error information.
type ErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// Meta holds pagination metadata.
type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

// Option mutates an Envelope before it is written.
type Option func(*Envelope)

func WithMessage(msg string) Option {
	return func(e *Envelope) { e.Message = msg }
}

func WithData(data any) Option {
	return func(e *Envelope) { e.Data = data }
}

func WithMeta(meta *Meta) Option {
	return func(e *Envelope) { e.Meta = meta }
}

func WithError(code, message string, details ...map[string]string) Option {
	return func(e *Envelope) {
		eb := &ErrorBody{Code: code, Message: message}
		if len(details) > 0 {
			eb.Details = details[0]
		}
		e.Error = eb
	}
}

// Write is the single entry point for all JSON responses.
func Write(w http.ResponseWriter, status int, opts ...Option) {
	e := &Envelope{Success: status < 400}
	for _, o := range opts {
		o(e)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(e) //nolint:errcheck
}
