package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAskMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "ask_messages", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("conversation_id")
		table.TinyInteger("msg_type").Default(0)
		table.Text("content")
		table.Text("citations_json").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Index("conversation_id", "created_at").Name("idx_ask_messages_window")
	})
}
