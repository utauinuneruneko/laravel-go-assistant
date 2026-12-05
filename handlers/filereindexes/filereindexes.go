package filereindexes

import (
	"net/http"

	"app/actions"
	"app/handlers"
	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	fileID, err := handlers.ParseID(r, "file")
	if err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", err.Error())
	}

	enqueued, err := actions.ReindexFile(r, fileID)
	if err != nil {
		if db.IsNotFound(err) {
			return handlers.Fail(http.StatusNotFound, "not_found", "file not found")
		}
		return handlers.Fail(http.StatusInternalServerError, "reindex_error", err.Error())
	}

	return handlers.OK(http.StatusAccepted, map[string]any{
		"file_id":          fileID,
		"enqueued":         enqueued,
		"embedding_status": models.EmbeddingStatusPending,
	})
}
