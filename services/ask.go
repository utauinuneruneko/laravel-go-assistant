package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strings"
	"time"

	"app/models"
	"app/ollama"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

var ErrNoChunks = errors.New("no indexed chunks available for this workspace")

const (
	defaultMaxTokens = 600
	rewriteMaxTokens = 128
)

type Citation struct {
	FileID     int64   `json:"file_id"`
	Filename   string  `json:"filename"`
	ChunkID    int64   `json:"chunk_id"`
	ChunkIndex int64   `json:"chunk_index"`
	Content    string  `json:"content"`
	Score      float64 `json:"score"`
}

type AskResult struct {
	Answer    string     `json:"answer"`
	Citations []Citation `json:"citations"`
	Token     string     `json:"-"`
}

type AskConfig struct {
	EmbedModel     string
	ChatModel      string
	MaxTokens      int
	RewriteEnabled bool
	RewriteModel   string
	RewriteTimeout time.Duration
}

type AskService struct {
	ollama         *ollama.Client
	conversations  *ConversationService
	embedModel     string
	chatModel      string
	maxTokens      int
	rewriteModel   string
	rewriteEnabled bool
	rewriteTimeout time.Duration
}

func NewAskService(client *ollama.Client, conversations *ConversationService, cfg AskConfig) *AskService {
	if cfg.EmbedModel == "" {
		cfg.EmbedModel = "bge-m3"
	}
	if cfg.ChatModel == "" {
		cfg.ChatModel = "qwen2.5:3b"
	}
	if cfg.RewriteTimeout <= 0 {
		cfg.RewriteTimeout = 3 * time.Second
	}
	if cfg.RewriteModel == "" {
		cfg.RewriteModel = cfg.ChatModel
	}
	if cfg.MaxTokens <= 0 {
		cfg.MaxTokens = defaultMaxTokens
	}

	return &AskService{
		ollama:         client,
		conversations:  conversations,
		embedModel:     cfg.EmbedModel,
		chatModel:      cfg.ChatModel,
		maxTokens:      cfg.MaxTokens,
		rewriteModel:   cfg.RewriteModel,
		rewriteEnabled: cfg.RewriteEnabled,
		rewriteTimeout: cfg.RewriteTimeout,
	}
}

func (s *AskService) Ask(ctx context.Context, workspaceID int64, question string, topK int, sessionToken string) (*AskResult, error) {
	askedAt := date.Now(ctx)

	if _, err := model.Find[models.Workspace](ctx, workspaceID); err != nil {
		return nil, err
	}
	if topK <= 0 {
		topK = 4
	}

	conversation, err := s.conversations.ResolveOrCreate(ctx, workspaceID, sessionToken)
	if err != nil {
		return nil, err
	}

	history, err := s.conversations.RecentTurns(ctx, conversation.ID)
	if err != nil {
		return nil, err
	}

	searchQuery := question
	if s.rewriteEnabled && len(history) > 0 {
		searchQuery = s.rewrite(ctx, history, question)
	}

	chunks, err := model.Query[models.Chunk]().
		WhereEq("workspace_id", workspaceID).
		OrderBy("file_id").
		OrderBy("chunk_index").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("list chunks: %w", err)
	}

	candidates := make([]scoredChunk, 0, len(chunks))
	for _, chunk := range chunks {
		if chunk.EmbeddingJSON == nil || strings.TrimSpace(*chunk.EmbeddingJSON) == "" {
			continue
		}

		var vector []float32
		if err := json.Unmarshal([]byte(*chunk.EmbeddingJSON), &vector); err != nil || len(vector) == 0 {
			continue
		}
		candidates = append(candidates, scoredChunk{chunk: chunk, vector: vector})
	}
	if len(candidates) == 0 {
		return nil, ErrNoChunks
	}

	queryVectors, err := s.ollama.Embed(ctx, s.embedModel, []string{searchQuery})
	if err != nil {
		return nil, fmt.Errorf("embed question: %w", err)
	}
	if len(queryVectors) != 1 || len(queryVectors[0]) == 0 {
		return nil, errors.New("no embedding returned for question")
	}

	queryVector := queryVectors[0]
	for i := range candidates {
		candidates[i].score = cosineSimilarity(queryVector, candidates[i].vector)
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].score == candidates[j].score {
			return candidates[i].chunk.ID < candidates[j].chunk.ID
		}
		return candidates[i].score > candidates[j].score
	})

	topK = min(topK, len(candidates))
	top := candidates[:topK]
	filenames, err := s.filenamesFor(ctx, top)
	if err != nil {
		return nil, fmt.Errorf("load citation filenames: %w", err)
	}

	var sections strings.Builder
	citations := make([]Citation, 0, topK)
	for i, candidate := range top {
		chunk := candidate.chunk
		filename := filenames[chunk.FileID]
		fmt.Fprintf(&sections, "[%d] file=%q chunk=%d\n%s\n\n", i+1, filename, chunk.ChunkIndex, chunk.Content)
		citations = append(citations, Citation{
			FileID:     chunk.FileID,
			Filename:   filename,
			ChunkID:    chunk.ID,
			ChunkIndex: chunk.ChunkIndex,
			Content:    chunk.Content,
			Score:      candidate.score,
		})
	}

	answer, err := s.ollama.ChatWithOptions(ctx, s.chatModel, buildMessages(history, buildPrompt(question, sections.String())), ollama.ChatOptions{NumPredict: s.maxTokens})
	if err != nil {
		return nil, fmt.Errorf("chat: %w", err)
	}

	encodedCitations, err := json.Marshal(citations)
	if err != nil {
		return nil, fmt.Errorf("encode citations: %w", err)
	}
	if err := s.conversations.AppendTurn(ctx, conversation.ID, askedAt, question, answer, string(encodedCitations)); err != nil {
		slog.ErrorContext(ctx, "store conversation turn", "conversation_id", conversation.ID, "error", err)
	}

	return &AskResult{Answer: answer, Citations: citations, Token: conversation.SessionToken}, nil
}

func (s *AskService) rewrite(ctx context.Context, history []models.AskMessage, question string) string {
	rewriteCtx, cancel := context.WithTimeout(ctx, s.rewriteTimeout)
	defer cancel()

	var transcript strings.Builder
	for _, message := range history {
		fmt.Fprintf(&transcript, "%s: %s\n", message.MsgType.Role(), message.Content)
	}

	rewritten, err := s.ollama.ChatWithOptions(rewriteCtx, s.rewriteModel, []ollama.ChatMessage{
		{Role: "system", Content: rewritePrompt},
		{Role: "user", Content: fmt.Sprintf("Conversation:\n%s\n\nFollow-up question: %s\n\nStandalone search query:", transcript.String(), question)},
	}, ollama.ChatOptions{NumPredict: rewriteMaxTokens})
	if err != nil {
		slog.WarnContext(ctx, "rewrite follow-up question", "error", err)

		return question
	}

	rewritten = strings.TrimSpace(rewritten)
	if rewritten == "" {
		return question
	}

	return rewritten
}

func (s *AskService) filenamesFor(ctx context.Context, chunks []scoredChunk) (map[int64]string, error) {
	ids := make([]int64, 0, len(chunks))
	seen := make(map[int64]struct{}, len(chunks))
	for _, candidate := range chunks {
		if _, ok := seen[candidate.chunk.FileID]; ok {
			continue
		}
		seen[candidate.chunk.FileID] = struct{}{}
		ids = append(ids, candidate.chunk.FileID)
	}

	files, err := model.Query[models.File]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}

	filenames := make(map[int64]string, len(ids))
	for _, file := range files {
		filenames[file.ID] = file.Filename
	}
	for _, id := range ids {
		if _, ok := filenames[id]; !ok {
			filenames[id] = fmt.Sprintf("file#%d", id)
		}
	}

	return filenames, nil
}

type scoredChunk struct {
	chunk  models.Chunk
	vector []float32
	score  float64
}

func cosineSimilarity(a, b []float32) float64 {
	n := min(len(a), len(b))
	if n == 0 {
		return 0
	}

	var dot, normA, normB float64
	for i := 0; i < n; i++ {
		x, y := float64(a[i]), float64(b[i])
		dot += x * y
		normA += x * x
		normB += y * y
	}
	if normA == 0 || normB == 0 {
		return 0
	}

	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func buildMessages(history []models.AskMessage, prompt string) []ollama.ChatMessage {
	messages := make([]ollama.ChatMessage, 0, len(history)+2)
	messages = append(messages, ollama.ChatMessage{Role: "system", Content: systemPrompt})
	for _, message := range history {
		messages = append(messages, ollama.ChatMessage{Role: message.MsgType.Role(), Content: message.Content})
	}

	return append(messages, ollama.ChatMessage{Role: "user", Content: prompt})
}

const systemPrompt = `You are a precise, honest assistant answering questions using provided context chunks. Rules:
1. Base your answer strictly on the numbered context chunks below. Do not invent facts, names, or numbers.
2. Use bracketed citations like [1], [2] to reference supporting chunks.
3. If the chunks do not contain enough information, explicitly say: "The provided documents do not contain enough information to answer this question."
4. Structure your response clearly:
   - Start with a direct, concise answer to the question.
   - Add supporting details, explanations, or examples in the following sentences or bullet points.
   - For long or complex topics, use short sections with headings (e.g., ### Definition, ### Key Features, ### Practical Considerations).
5. Aim for completeness: cover the main points from the chunks rather than a minimal one-liner, but avoid unnecessary filler or repetition.
6. The conversation history shows earlier turns. Use it to resolve pronouns and follow-up references, but keep grounding the answer in the context chunks.`

const rewritePrompt = `You rewrite follow-up questions into one standalone search query for a document retrieval system.
Rules:
1. Use the conversation only to resolve pronouns, omissions, and references.
2. Keep every concrete entity, name, number, and qualifier from the follow-up question.
3. Output a single standalone search query with no explanation and no quotes.`

func buildPrompt(question, sections string) string {
	return fmt.Sprintf("Context chunks:\n%s\n\nQuestion: %s\n\nProvide a detailed, well-structured answer with bracketed citations.", sections, question)
}
