package files

import (
	"net/http"

	"app/actions"
	"app/handlers"
	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type StoreInput struct {
	File *web.Upload `json:"file"`
}

func (f *StoreInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	workspaceID, err := handlers.ParseID(r, "workspace")
	if err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", err.Error())
	}

	var form StoreInput
	if err := r.ValidateInto(&form); err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", "missing 'file' field")
	}

	contents, err := form.File.Open()
	if err != nil {
		return handlers.Fail(http.StatusInternalServerError, "io_error", err.Error())
	}
	defer contents.Close()

	result, err := actions.UploadFile(r, actions.UploadInput{
		WorkspaceID: workspaceID,
		Filename:    form.File.Name,
		MimeType:    form.File.ContentType(),
		Content:     contents,
	})
	if err != nil {
		if db.IsNotFound(err) {
			return handlers.Fail(http.StatusNotFound, "not_found", "workspace not found")
		}
		return handlers.Fail(http.StatusInternalServerError, "upload_error", err.Error())
	}

	status := http.StatusOK
	if result.Status == actions.UploadCreated {
		status = http.StatusCreated
	}

	return handlers.OK(status, result.File)
}

func Index(r *web.Request) *web.Response {
	workspaceID, err := handlers.ParseID(r, "workspace")
	if err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", err.Error())
	}

	files, err := model.Query[models.File]().
		WhereEq("workspace_id", workspaceID).
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return handlers.Fail(http.StatusInternalServerError, "db_error", err.Error())
	}

	return handlers.OK(http.StatusOK, files)
}

func Destroy(r *web.Request) *web.Response {
	fileID, err := handlers.ParseID(r, "file")
	if err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", err.Error())
	}

	if err := actions.DeleteFile(r, fileID); err != nil {
		if db.IsNotFound(err) {
			return handlers.Fail(http.StatusNotFound, "not_found", "file not found")
		}
		return handlers.Fail(http.StatusInternalServerError, "delete_error", err.Error())
	}

	return handlers.OK(http.StatusNoContent, nil)
}
