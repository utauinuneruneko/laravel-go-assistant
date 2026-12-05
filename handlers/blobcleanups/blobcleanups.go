package blobcleanups

import (
	"net/http"

	"app/actions"
	"app/handlers"
	"app/services"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	minAge := services.From(r).AdminCleanupMinAge
	result, err := actions.SweepOrphans(r, minAge)
	if err != nil {
		return handlers.Fail(http.StatusInternalServerError, "cleanup_error", err.Error())
	}

	return handlers.OK(http.StatusOK, map[string]any{
		"scanned": result.Scanned,
		"removed": result.Removed,
		"min_age": minAge.String(),
	})
}
