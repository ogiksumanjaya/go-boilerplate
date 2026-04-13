package handler

import (
	"net/http"

	"github.com/gixtech/go-boilerplate/pkg/apierror"
	"github.com/gixtech/go-boilerplate/pkg/response"
)

func failError(w http.ResponseWriter, err error) {
	status, code, msg := apierror.MapDomainError(err)
	response.Write(w, status, response.WithError(code, msg))
}
