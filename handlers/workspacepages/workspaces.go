package workspacepages

import (
	"app/models"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	return inertia.Render("Workspaces/Index", inertia.Props{})
}

func Show(r *web.Request) *web.Response {
	workspace, err := model.FromRoute[models.Workspace](r, "workspace")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Workspaces/Show", inertia.Props{
		"workspaceId": workspace.ID,
	})
}
