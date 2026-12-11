package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAskConversationsTable(ctx context.Context) error {
	return schema.Create(ctx, "ask_conversations", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("workspace_id")
		table.Text("session_token")
		table.Timestamp("last_active_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("workspace_id", "session_token", "last_active_at").Name("idx_ask_conversations_lookup")
		table.Index("last_active_at").Name("idx_ask_conversations_active")
	})
}
