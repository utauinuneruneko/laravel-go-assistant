package models

import "time"

type EmbeddingStatus int8

const (
	EmbeddingStatusPending    EmbeddingStatus = 0
	EmbeddingStatusProcessing EmbeddingStatus = 1
	EmbeddingStatusDone       EmbeddingStatus = 2
	EmbeddingStatusFailed     EmbeddingStatus = 3
)

func (s EmbeddingStatus) String() string {
	switch s {
	case EmbeddingStatusPending:
		return "pending"
	case EmbeddingStatusProcessing:
		return "processing"
	case EmbeddingStatusDone:
		return "done"
	case EmbeddingStatusFailed:
		return "failed"
	default:
		return "unknown"
	}
}

func (s EmbeddingStatus) MarshalJSON() ([]byte, error) {
	return []byte(`"` + s.String() + `"`), nil
}

func StatusFromString(s string) (EmbeddingStatus, bool) {
	switch s {
	case "pending":
		return EmbeddingStatusPending, true
	case "processing":
		return EmbeddingStatusProcessing, true
	case "done":
		return EmbeddingStatusDone, true
	case "failed":
		return EmbeddingStatusFailed, true
	default:
		return 0, false
	}
}

type File struct {
	ID               int64           `json:"id"`
	WorkspaceID      int64           `json:"workspace_id"`
	Filename         string          `json:"filename"`
	Size             int64           `json:"size"`
	MimeType         *string         `json:"mime_type"`
	Path             string          `json:"-"`
	ContentHash      *string         `json:"-"`
	ChunkCount       int64           `json:"chunk_count,omitempty" db:",default"`
	EmbeddingStatus  EmbeddingStatus `json:"embedding_status" db:",default"`
	EmbeddingVersion int64           `json:"embedding_version" db:",default"`
	EmbeddingModel   *string         `json:"embedding_model,omitempty"`
	LastEmbeddedAt   *time.Time      `json:"last_embedded_at,omitempty"`
	EmbeddingError   *string         `json:"embedding_error,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`

	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
	Chunks    []Chunk    `json:"chunks,omitzero" model:"has_many"`
}
