package workspaces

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
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (f *StoreInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required),
		rule.Field(&f.Description),
	)
}

func Store(r *web.Request) *web.Response {
	var form StoreInput
	if err := r.ValidateInto(&form); err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", err.Error())
	}

	workspace := models.Workspace{Name: form.Name, Description: form.Description}
	if err := model.Create(r, &workspace); err != nil {
		return handlers.Fail(http.StatusInternalServerError, "db_error", err.Error())
	}

	return handlers.OK(http.StatusCreated, workspace)
}

func Index(r *web.Request) *web.Response {
	workspaces, err := model.Query[models.Workspace]().OrderByDesc("created_at").Get(r)
	if err != nil {
		return handlers.Fail(http.StatusInternalServerError, "db_error", err.Error())
	}

	return handlers.OK(http.StatusOK, workspaces)
}

func Show(r *web.Request) *web.Response {
	workspaceID, err := handlers.ParseID(r, "workspace")
	if err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", err.Error())
	}

	workspace, err := model.Find[models.Workspace](r, workspaceID)
	if err != nil {
		return workspaceError(err)
	}

	return handlers.OK(http.StatusOK, workspace)
}

type UpdateInput struct {
	Name        validation.Sometimes[string]  `json:"name"`
	Description validation.Sometimes[*string] `json:"description"`
}

func (f *UpdateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required),
		rule.Field(&f.Description),
	)
}

func Update(r *web.Request) *web.Response {
	workspaceID, err := handlers.ParseID(r, "workspace")
	if err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", err.Error())
	}

	var form UpdateInput
	if err := r.ValidateInto(&form); err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", err.Error())
	}

	workspace, err := model.Find[models.Workspace](r, workspaceID)
	if err != nil {
		return workspaceError(err)
	}

	if err := model.Update(r, &workspace, db.Values{
		"name":        form.Name,
		"description": form.Description,
	}); err != nil {
		return workspaceError(err)
	}

	return handlers.OK(http.StatusOK, workspace)
}

func Destroy(r *web.Request) *web.Response {
	workspaceID, err := handlers.ParseID(r, "workspace")
	if err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", err.Error())
	}

	if err := actions.DeleteWorkspace(r, workspaceID); err != nil {
		if db.IsNotFound(err) {
			return handlers.Fail(http.StatusNotFound, "not_found", "workspace not found")
		}
		return handlers.Fail(http.StatusInternalServerError, "delete_error", err.Error())
	}

	return handlers.OK(http.StatusNoContent, nil)
}

func workspaceError(err error) *web.Response {
	if db.IsNotFound(err) {
		return handlers.Fail(http.StatusNotFound, "not_found", "workspace not found")
	}

	return handlers.Fail(http.StatusInternalServerError, "db_error", err.Error())
}
