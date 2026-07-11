package errors

import (
	"errors"
	"net/http"
)

type HTTPError struct {
	StatusCode int    `json:"-"`
	Message    string `json:"message"`
}

func MapError(err error) HTTPError {

	switch {

	case errors.Is(err, ErrAccountNotFound):
		return HTTPError{
			StatusCode: http.StatusNotFound,
			Message:    err.Error(),
		}

	case errors.Is(err, ErrDuplicateEmail):
		return HTTPError{
			StatusCode: http.StatusConflict,
			Message:    err.Error(),
		}

	case errors.Is(err, ErrInsufficientFunds):
		return HTTPError{
			StatusCode: http.StatusBadRequest,
			Message:    err.Error(),
		}

	case errors.Is(err, ErrInvalidAccount):
		return HTTPError{
			StatusCode: http.StatusBadRequest,
			Message:    err.Error(),
		}

	default:
		return HTTPError{
			StatusCode: http.StatusInternalServerError,
			Message:    "internal server error",
		}
	}
}
