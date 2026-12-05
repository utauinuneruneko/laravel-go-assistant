package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChunksTable(ctx context.Context) error {
	return schema.Create(ctx, "chunks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("file_id").Constrained().CascadeOnDelete()
		table.ForeignID("workspace_id")
		table.Integer("chunk_index")
		table.Text("content")
		table.Integer("char_count")
		table.Text("embedding_json").Nullable()
		table.Integer("embedding_dim").Nullable()
		table.Text("embedding_model").Nullable()
		table.Integer("embedding_version").Default(0)
		table.Timestamp("created_at").UseCurrent()

		table.Unique("file_id", "chunk_index").Name("uq_chunks_file_index")
		table.Index("workspace_id").Name("idx_chunks_workspace")
	})
}
