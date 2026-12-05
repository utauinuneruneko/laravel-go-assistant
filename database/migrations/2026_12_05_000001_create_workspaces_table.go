package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkspacesTable(ctx context.Context) error {
	return schema.Create(ctx, "workspaces", func(table *schema.Blueprint) {
		table.ID()
		table.Text("name")
		table.Text("description").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("name").Name("idx_workspaces_name")
	})
}
