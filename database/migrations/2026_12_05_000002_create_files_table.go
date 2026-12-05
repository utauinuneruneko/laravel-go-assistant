package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFilesTable(ctx context.Context) error {
	return schema.Create(ctx, "files", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.Text("filename")
		table.Integer("size")
		table.Text("mime_type").Nullable()
		table.Text("path")
		table.Text("content_hash").Nullable()
		table.Integer("chunk_count").Default(0)
		table.TinyInteger("embedding_status").Default(0)
		table.Integer("embedding_version").Default(0)
		table.Text("embedding_model").Nullable()
		table.Timestamp("last_embedded_at").Nullable()
		table.Text("embedding_error").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("workspace_id").Name("idx_files_workspace")
		table.Index("embedding_status").Name("idx_files_status")
	})
}
