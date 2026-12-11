package models

import "time"

type AskConversation struct {
	ID           int64      `json:"id"`
	WorkspaceID  int64      `json:"workspace_id"`
	SessionToken string     `json:"session_token"`
	LastActiveAt *time.Time `json:"last_active_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
}
