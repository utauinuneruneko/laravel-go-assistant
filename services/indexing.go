package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"app/models"
	"app/ollama"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
)

type Indexer struct {
	ollama  *ollama.Client
	chunker *Chunker
	model   string
	version int64
	batch   int
}

func NewIndexer(client *ollama.Client, chunker *Chunker, modelName string, version int64, batch int) *Indexer {
	if modelName == "" {
		modelName = "nomic-embed-text"
	}
	if batch <= 0 {
		batch = 16
	}

	return &Indexer{
		ollama:  client,
		chunker: chunker,
		model:   modelName,
		version: version,
		batch:   batch,
	}
}

func (s *Indexer) IndexFile(ctx context.Context, fileID int64) error {
	file, err := model.Find[models.File](ctx, fileID)
	if err != nil {
		return fmt.Errorf("load file: %w", err)
	}

	claimed, err := s.markProcessing(ctx, fileID)
	if err != nil {
		return fmt.Errorf("mark file processing: %w", err)
	}
	if !claimed {
		return nil
	}

	if err := s.index(ctx, &file); err != nil {
		if failureErr := s.recordFailure(ctx, fileID, err); failureErr != nil {
			slog.ErrorContext(ctx, "record indexing failure", "file_id", fileID, "error", failureErr)
		}
		return fmt.Errorf("index file %d: %w", fileID, err)
	}

	return nil
}

func (s *Indexer) index(ctx context.Context, file *models.File) error {
	contents, err := storage.Use("documents").ReadStream(ctx, file.Path)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}
	defer contents.Close()

	data, err := io.ReadAll(contents)
	if err != nil {
		return fmt.Errorf("read file contents: %w", err)
	}

	mimeType := ""
	if file.MimeType != nil {
		mimeType = *file.MimeType
	}
	if !isTextFile(mimeType, file.Filename, data) {
		return errors.New("unsupported file type: only text files can be indexed")
	}

	pieces := s.chunker.Split(string(data))
	if len(pieces) == 0 {
		return errors.New("file contains no indexable text")
	}

	chunks := make([]models.Chunk, 0, len(pieces))
	for start := 0; start < len(pieces); start += s.batch {
		if err := ctx.Err(); err != nil {
			return err
		}

		end := min(start+s.batch, len(pieces))
		batch := pieces[start:end]
		vectors, err := s.ollama.Embed(ctx, s.model, batch)
		if err != nil {
			return fmt.Errorf("embed chunks %d-%d: %w", start, end, err)
		}
		if len(vectors) != len(batch) {
			return fmt.Errorf("embed chunks %d-%d: got %d embeddings for %d inputs", start, end, len(vectors), len(batch))
		}

		for offset, vector := range vectors {
			encoded, err := json.Marshal(vector)
			if err != nil {
				return fmt.Errorf("encode embedding: %w", err)
			}

			embeddingJSON := string(encoded)
			embeddingDim := int64(len(vector))
			chunks = append(chunks, models.Chunk{
				FileID:           file.ID,
				WorkspaceID:      file.WorkspaceID,
				ChunkIndex:       int64(start + offset),
				Content:          batch[offset],
				CharCount:        int64(RuneLen(batch[offset])),
				EmbeddingJSON:    &embeddingJSON,
				EmbeddingDim:     &embeddingDim,
				EmbeddingModel:   &s.model,
				EmbeddingVersion: s.version,
			})
		}
	}

	return s.saveChunks(ctx, file.ID, chunks)
}

func (s *Indexer) markProcessing(ctx context.Context, fileID int64) (bool, error) {
	updated, err := model.Query[models.File]().
		WhereEq("id", fileID).
		WhereIn("embedding_status", []models.EmbeddingStatus{
			models.EmbeddingStatusPending,
			models.EmbeddingStatusFailed,
		}).
		Update(ctx, db.Values{
			"embedding_status": models.EmbeddingStatusProcessing,
			"embedding_error":  nil,
		})

	return updated == 1, err
}

func (s *Indexer) saveChunks(ctx context.Context, fileID int64, chunks []models.Chunk) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Chunk]().WhereEq("file_id", fileID).Delete(ctx); err != nil {
			return fmt.Errorf("delete old chunks: %w", err)
		}

		for batch := range slices.Chunk(chunks, 100) {
			rows := make([]db.Values, 0, len(batch))
			for _, chunk := range batch {
				rows = append(rows, db.Values{
					"file_id":           chunk.FileID,
					"workspace_id":      chunk.WorkspaceID,
					"chunk_index":       chunk.ChunkIndex,
					"content":           chunk.Content,
					"char_count":        chunk.CharCount,
					"embedding_json":    chunk.EmbeddingJSON,
					"embedding_dim":     chunk.EmbeddingDim,
					"embedding_model":   chunk.EmbeddingModel,
					"embedding_version": chunk.EmbeddingVersion,
				})
			}

			if err := db.Table("chunks").Insert(ctx, rows...); err != nil {
				return fmt.Errorf("insert chunks: %w", err)
			}
		}

		updated, err := model.Query[models.File]().WhereEq("id", fileID).Update(ctx, db.Values{
			"embedding_status":  models.EmbeddingStatusDone,
			"chunk_count":       int64(len(chunks)),
			"embedding_model":   s.model,
			"embedding_version": s.version,
			"last_embedded_at":  date.Now(ctx),
			"embedding_error":   nil,
		})
		if err != nil {
			return fmt.Errorf("mark file done: %w", err)
		}
		if updated == 0 {
			return &db.NotFoundError{Table: "files"}
		}

		return nil
	})
}

func (s *Indexer) recordFailure(ctx context.Context, fileID int64, indexErr error) error {
	message := truncateError(indexErr.Error(), 1000)
	_, err := model.Query[models.File]().WhereEq("id", fileID).Update(ctx, db.Values{
		"embedding_status": models.EmbeddingStatusFailed,
		"embedding_error":  message,
	})

	return err
}

func isTextFile(mimeType, filename string, data []byte) bool {
	mimeType = strings.ToLower(strings.TrimSpace(mimeType))
	if strings.HasPrefix(mimeType, "text/") {
		return true
	}

	switch strings.ToLower(path.Ext(filename)) {
	case ".txt", ".md", ".markdown", ".rst",
		".csv", ".tsv", ".json", ".jsonl",
		".xml", ".yaml", ".yml", ".toml",
		".html", ".htm", ".log":
		return true
	}

	return len(data) > 0 && utf8.Valid(data) && !bytes.Contains(data, []byte{0})
}

func truncateError(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	return s[:maxLen]
}
