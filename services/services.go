package services

import (
	"context"
	"time"

	"app/ollama"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Ask                *AskService
	Indexer            *Indexer
	AdminToken         string
	AdminCleanupMinAge time.Duration
}

func New(env *config.Env, app *laravel.App) Services {
	client := ollama.NewClient(
		env.String("OLLAMA_BASE_URL", "http://localhost:11434"),
		time.Duration(env.Int("OLLAMA_TIMEOUT_SECONDS", 60))*time.Second,
	)
	chunker := NewChunker(
		env.Int("RAG_CHUNK_SIZE", 800),
		env.Int("RAG_CHUNK_OVERLAP", 100),
		env.Int("RAG_MAX_CHUNKS", 500),
	)
	embedModel := env.String("RAG_EMBED_MODEL", "nomic-embed-text")

	return Services{
		Ask: NewAskService(
			client,
			embedModel,
			env.String("RAG_CHAT_MODEL", "qwen2.5:0.5b"),
		),
		Indexer: NewIndexer(
			client,
			chunker,
			embedModel,
			int64(env.Int("RAG_EMBEDDING_VERSION", 1)),
			env.Int("RAG_EMBED_BATCH", 16),
		),
		AdminToken:         env.String("ADMIN_TOKEN", ""),
		AdminCleanupMinAge: time.Duration(env.Int("ADMIN_CLEANUP_MIN_AGE_SECONDS", 86400)) * time.Second,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
