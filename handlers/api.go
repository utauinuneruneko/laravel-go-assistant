package handlers

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"
)

type APIResponse struct {
	Success bool       `json:"success"`
	Data    any        `json:"data,omitempty"`
	Error   *ErrorInfo `json:"error,omitempty"`
}

type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func OK(status int, data any) *web.Response {
	if status == http.StatusNoContent {
		return web.NoContent()
	}

	return web.JSON(APIResponse{Success: true, Data: data}).WithStatus(status)
}

func Fail(status int, code, message string) *web.Response {
	return web.JSON(APIResponse{
		Success: false,
		Error:   &ErrorInfo{Code: code, Message: message},
	}).WithStatus(status)
}

func ParseID(r *web.Request, key string) (int64, error) {
	return strconv.ParseInt(r.PathValue(key), 10, 64)
}
