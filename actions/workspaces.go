package actions

import (
	"context"
	"fmt"
	"log/slog"

	"app/models"
	"app/services"
	"go.laravel.com/model"
	"go.laravel.com/storage"
)

func DeleteWorkspace(ctx context.Context, workspaceID int64) error {
	workspace, err := model.Find[models.Workspace](ctx, workspaceID)
	if err != nil {
		return err
	}

	files, err := model.Query[models.File]().WhereEq("workspace_id", workspaceID).Get(ctx)
	if err != nil {
		return fmt.Errorf("list workspace files: %w", err)
	}

	if err := services.From(ctx).Conversations.PurgeForWorkspace(ctx, workspaceID); err != nil {
		return fmt.Errorf("delete workspace conversations: %w", err)
	}

	if err := model.Delete(ctx, &workspace); err != nil {
		return err
	}

	disk := storage.Use("documents")
	for _, file := range files {
		if file.Path == "" {
			continue
		}
		if err := disk.Delete(ctx, file.Path); err != nil {
			slog.ErrorContext(ctx, "delete workspace blob", "file_id", file.ID, "path", file.Path, "error", err)
		}
	}

	return nil
}
