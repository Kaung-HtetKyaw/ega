package ega

import "net/http"

var (
	ErrInternal = Error{
		Code:           "EKG50000",
		Message:        "internal server error",
		HTTPStatusCode: http.StatusInternalServerError,
	}
)
