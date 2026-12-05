package models

import "time"

type Chunk struct {
	ID               int64     `json:"id"`
	FileID           int64     `json:"file_id"`
	WorkspaceID      int64     `json:"workspace_id"`
	ChunkIndex       int64     `json:"chunk_index"`
	Content          string    `json:"content"`
	CharCount        int64     `json:"char_count"`
	EmbeddingJSON    *string   `json:"-"`
	EmbeddingDim     *int64    `json:"embedding_dim"`
	EmbeddingModel   *string   `json:"embedding_model"`
	EmbeddingVersion int64     `json:"embedding_version" db:",default"`
	CreatedAt        time.Time `json:"created_at"`

	File      *File      `json:"file,omitzero" model:"belongs_to"`
	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
}
