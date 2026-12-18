package routes

import (
	"time"

	"app/handlers/blobcleanups"
	"app/handlers/filereindexes"
	"app/handlers/files"
	"app/handlers/questions"
	"app/handlers/workspaces"
	appmiddleware "app/middleware"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/workspaces", workspaces.Store)
	route.Get("/workspaces", workspaces.Index)
	route.Get("/workspaces/{workspace}", workspaces.Show)
	route.Put("/workspaces/{workspace}", workspaces.Update)
	route.Delete("/workspaces/{workspace}", workspaces.Destroy)

	route.Get("/workspaces/{workspace}/files", files.Index)
	route.Post("/workspaces/{workspace}/files", files.Store)
	route.Delete("/files/{file}", files.Destroy)
	route.Post("/files/{file}/reindex", filereindexes.Store)

	route.Post("/workspaces/{workspace}/ask", questions.Store).Timeout(2 * time.Minute)

	route.Middleware(appmiddleware.AdminToken{}).Post("/admin/cleanup-blobs", blobcleanups.Store)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
