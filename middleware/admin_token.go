package middleware

import (
	"crypto/subtle"
	"net/http"

	"app/handlers"
	"app/services"
	"go.laravel.com/web"
)

const adminTokenHeader = "X-Admin-Token"

type AdminToken struct{}

func (AdminToken) Handle(r *web.Request, next web.Next) *web.Response {
	token := services.From(r).AdminToken
	if token == "" {
		return handlers.Fail(
			http.StatusServiceUnavailable,
			"admin_disabled",
			"maintenance endpoints are disabled; configure ADMIN_TOKEN to enable them",
		)
	}

	provided := r.Header.Get(adminTokenHeader)
	if subtle.ConstantTimeCompare([]byte(provided), []byte(token)) != 1 {
		return handlers.Fail(http.StatusUnauthorized, "unauthorized", "invalid or missing "+adminTokenHeader)
	}

	return next(r)
}
