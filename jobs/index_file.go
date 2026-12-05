package jobs

import (
	"context"
	"time"

	"app/services"
	"go.laravel.com/db"
	"go.laravel.com/queue"
)

type IndexFile struct {
	FileID int64 `json:"file_id"`
}

func (j IndexFile) Handle(ctx context.Context) error {
	err := services.From(ctx).Indexer.IndexFile(ctx, j.FileID)
	if db.IsNotFound(err) {
		return queue.Delete()
	}

	return err
}

func (IndexFile) JobOptions() queue.Options {
	return queue.Options{
		Tries:   1,
		Timeout: 10 * time.Minute,
	}
}
