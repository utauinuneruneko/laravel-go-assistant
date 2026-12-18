package services

import (
	"context"
	"time"

	"app/ollama"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Ask                       *AskService
	Conversations             *ConversationService
	Indexer                   *Indexer
	AdminToken                string
	AdminCleanupMinAge        time.Duration
	ConversationCookie        string
	ConversationRetentionDays int
}

func New(env *config.Env, app *laravel.App) Services {
	client := ollama.NewClient(
		env.String("OLLAMA_BASE_URL", "http://localhost:11434"),
		time.Duration(env.Int("OLLAMA_TIMEOUT_SECONDS", 60))*time.Second,
	)
	chunker := NewChunker(
		env.Int("RAG_CHUNK_SIZE", 800),
		env.Int("RAG_CHUNK_OVERLAP", 200),
		env.Int("RAG_MAX_CHUNKS", 500),
	)
	embedModel := env.String("RAG_EMBED_MODEL", "bge-m3")
	conversations := NewConversationService(
		env.Int("RAG_HISTORY_TURNS", defaultHistoryTurns),
		env.Int("RAG_HISTORY_MAX_CHARS", defaultHistoryMaxChars),
	)

	return Services{
		Ask: NewAskService(
			client,
			conversations,
			AskConfig{
				EmbedModel:     embedModel,
				ChatModel:      env.String("RAG_CHAT_MODEL", "qwen2.5:3b"),
				MaxTokens:      env.Int("RAG_CHAT_MAX_TOKENS", defaultMaxTokens),
				RewriteEnabled: env.Bool("RAG_REWRITE_ENABLED", true),
				RewriteModel:   env.String("RAG_REWRITE_MODEL", ""),
				RewriteTimeout: time.Duration(env.Int("RAG_REWRITE_TIMEOUT_MS", 3000)) * time.Millisecond,
			},
		),
		Conversations: conversations,
		Indexer: NewIndexer(
			client,
			chunker,
			embedModel,
			int64(env.Int("RAG_EMBEDDING_VERSION", 1)),
			env.Int("RAG_EMBED_BATCH", 16),
		),
		AdminToken:                env.String("ADMIN_TOKEN", ""),
		AdminCleanupMinAge:        time.Duration(env.Int("ADMIN_CLEANUP_MIN_AGE_SECONDS", 86400)) * time.Second,
		ConversationCookie:        env.String("RAG_CONVERSATION_COOKIE", "rag_conv"),
		ConversationRetentionDays: env.Int("RAG_CONVERSATION_RETENTION_DAYS", 30),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
