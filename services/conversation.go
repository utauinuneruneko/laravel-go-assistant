package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"time"

	"app/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	defaultHistoryTurns    = 5
	defaultHistoryMaxChars = 3000
)

type ConversationService struct {
	turns    int
	maxChars int
}

func NewConversationService(turns, maxChars int) *ConversationService {
	if turns <= 0 {
		turns = defaultHistoryTurns
	}
	if maxChars <= 0 {
		maxChars = defaultHistoryMaxChars
	}

	return &ConversationService{turns: turns, maxChars: maxChars}
}

func (s *ConversationService) ResolveOrCreate(ctx context.Context, workspaceID int64, token string) (*models.AskConversation, error) {
	if token != "" {
		conversation, err := model.Query[models.AskConversation]().
			WhereEq("workspace_id", workspaceID).
			WhereEq("session_token", token).
			OrderByDesc("last_active_at").
			OrderByDesc("id").
			First(ctx)
		if err == nil {
			return &conversation, nil
		}
		if !db.IsNotFound(err) {
			return nil, fmt.Errorf("find conversation: %w", err)
		}
	}

	token, err := newSessionToken()
	if err != nil {
		return nil, fmt.Errorf("generate session token: %w", err)
	}

	now := date.Now(ctx)
	conversation := models.AskConversation{
		WorkspaceID:  workspaceID,
		SessionToken: token,
		LastActiveAt: &now,
	}
	if err := model.Create(ctx, &conversation); err != nil {
		return nil, fmt.Errorf("create conversation: %w", err)
	}

	return &conversation, nil
}

func (s *ConversationService) RecentTurns(ctx context.Context, conversationID int64) ([]models.AskMessage, error) {
	newest, err := model.Query[models.AskMessage]().
		WhereEq("conversation_id", conversationID).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(s.turns * 2).
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("list conversation messages: %w", err)
	}

	pairs := make([][2]models.AskMessage, 0, s.turns)
	chars := 0
	for i := 0; i+1 < len(newest); i += 2 {
		answer, question := newest[i], newest[i+1]
		if answer.MsgType != models.MsgTypeAssistant || question.MsgType != models.MsgTypeUser {
			break
		}

		size := RuneLen(question.Content) + RuneLen(answer.Content)
		if chars+size > s.maxChars {
			break
		}
		chars += size

		pairs = append(pairs, [2]models.AskMessage{question, answer})
	}

	slices.Reverse(pairs)

	turns := make([]models.AskMessage, 0, len(pairs)*2)
	for _, pair := range pairs {
		turns = append(turns, pair[0], pair[1])
	}

	return turns, nil
}

func (s *ConversationService) AppendTurn(ctx context.Context, conversationID int64, askedAt time.Time, question, answer, citationsJSON string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		userMessage := models.AskMessage{
			ConversationID: conversationID,
			MsgType:        models.MsgTypeUser,
			Content:        question,
			CreatedAt:      askedAt,
		}
		if err := model.Create(ctx, &userMessage); err != nil {
			return fmt.Errorf("store question: %w", err)
		}

		assistantMessage := models.AskMessage{
			ConversationID: conversationID,
			MsgType:        models.MsgTypeAssistant,
			Content:        answer,
			CitationsJSON:  &citationsJSON,
			CreatedAt:      date.Now(ctx),
		}
		if err := model.Create(ctx, &assistantMessage); err != nil {
			return fmt.Errorf("store answer: %w", err)
		}

		if _, err := model.Query[models.AskConversation]().WhereEq("id", conversationID).Update(ctx, db.Values{
			"last_active_at": date.Now(ctx),
		}); err != nil {
			return fmt.Errorf("touch conversation: %w", err)
		}

		return nil
	})
}

func (s *ConversationService) PurgeForWorkspace(ctx context.Context, workspaceID int64) error {
	conversations, err := model.Query[models.AskConversation]().WhereEq("workspace_id", workspaceID).Get(ctx)
	if err != nil {
		return fmt.Errorf("list workspace conversations: %w", err)
	}

	ids := make([]int64, 0, len(conversations))
	for _, conversation := range conversations {
		ids = append(ids, conversation.ID)
	}

	return s.purge(ctx, ids)
}

func (s *ConversationService) PurgeIdle(ctx context.Context, cutoff time.Time) (int64, error) {
	stale, err := model.Query[models.AskConversation]().WhereLt("last_active_at", cutoff).Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("list idle conversations: %w", err)
	}

	ids := make([]int64, 0, len(stale))
	for _, conversation := range stale {
		ids = append(ids, conversation.ID)
	}

	if err := s.purge(ctx, ids); err != nil {
		return 0, err
	}

	return int64(len(ids)), nil
}

func (s *ConversationService) purge(ctx context.Context, conversationIDs []int64) error {
	if len(conversationIDs) == 0 {
		return nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.AskMessage]().WhereIn("conversation_id", conversationIDs).Delete(ctx); err != nil {
			return fmt.Errorf("delete conversation messages: %w", err)
		}
		if _, err := model.Query[models.AskConversation]().WhereIn("id", conversationIDs).Delete(ctx); err != nil {
			return fmt.Errorf("delete conversations: %w", err)
		}

		return nil
	})
}

func newSessionToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return hex.EncodeToString(buf), nil
}
