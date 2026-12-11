package models

import "time"

type MsgType int8

const (
	MsgTypeUnknown   MsgType = 0
	MsgTypeUser      MsgType = 1
	MsgTypeAssistant MsgType = 2
)

func (t MsgType) Role() string {
	if t == MsgTypeAssistant {
		return "assistant"
	}

	return "user"
}

type AskMessage struct {
	ID             int64     `json:"id"`
	ConversationID int64     `json:"conversation_id"`
	MsgType        MsgType   `json:"msg_type" db:",default"`
	Content        string    `json:"content"`
	CitationsJSON  *string   `json:"citations_json,omitempty"`
	CreatedAt      time.Time `json:"created_at"`

	Conversation *AskConversation `json:"conversation,omitzero" model:"belongs_to"`
}
