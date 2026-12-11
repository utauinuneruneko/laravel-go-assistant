package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/date"

	"app/services"
)

// PruneConversations deletes ask conversations that have been idle for too long.
type PruneConversations struct {
	days int
}

func (*PruneConversations) Name() string { return "conversations:prune" }

func (*PruneConversations) Description() string {
	return "Delete ask conversations that have been idle for too long"
}

func (p *PruneConversations) Flags(flags *flag.FlagSet) {
	flags.IntVar(&p.days, "days", 0, "Delete conversations idle for more than this many `days` (0 uses the configured default)")
}

func (p *PruneConversations) Run(ctx context.Context, c *console.Console) error {
	days := p.days
	if days <= 0 {
		days = services.From(ctx).ConversationRetentionDays
	}

	deleted, err := services.From(ctx).Conversations.PurgeIdle(ctx, date.Now(ctx).AddDate(0, 0, -days))
	if err != nil {
		return err
	}

	c.Successf("Deleted %d idle conversations.", deleted)

	return nil
}
