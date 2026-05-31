package utils

import (
	"errors"
	"net/http"

	httprequest "github.com/jesseinvent/rpc-circuit-breaker/internal/pkg/http_request"
)

func CheckProviderHttpErrorResponse(errResponse *httprequest.HttpErrorResponse) (error) {
	if errResponse.StatusCode == http.StatusTooManyRequests || errResponse.StatusCode >= 500 {
		return  errors.New("unavailable")
	}

	return  errors.New(errResponse.Message)
}