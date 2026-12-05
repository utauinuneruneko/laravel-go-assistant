package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"app/models"
	"app/ollama"
	"go.laravel.com/model"
)

var ErrNoChunks = errors.New("no indexed chunks available for this workspace")

type Citation struct {
	FileID    int64   `json:"file_id"`
	Filename  string  `json:"filename"`
	ChunkID   int64   `json:"chunk_id"`
	ChunkIndex int64  `json:"chunk_index"`
	Content   string  `json:"content"`
	Score     float64 `json:"score"`
}

type AskResult struct {
	Answer    string     `json:"answer"`
	Citations []Citation `json:"citations"`
}

type AskService struct {
	ollama     *ollama.Client
	embedModel string
	chatModel  string
}

func NewAskService(client *ollama.Client, embedModel, chatModel string) *AskService {
	if embedModel == "" {
		embedModel = "nomic-embed-text"
	}
	if chatModel == "" {
		chatModel = "qwen2.5:0.5b"
	}

	return &AskService{ollama: client, embedModel: embedModel, chatModel: chatModel}
}

func (s *AskService) Ask(ctx context.Context, workspaceID int64, question string, topK int) (*AskResult, error) {
	if _, err := model.Find[models.Workspace](ctx, workspaceID); err != nil {
		return nil, err
	}
	if topK <= 0 {
		topK = 5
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

	queryVectors, err := s.ollama.Embed(ctx, s.embedModel, []string{question})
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

	answer, err := s.ollama.Chat(ctx, s.chatModel, []ollama.ChatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: buildPrompt(question, sections.String())},
	})
	if err != nil {
		return nil, fmt.Errorf("chat: %w", err)
	}

	return &AskResult{Answer: answer, Citations: citations}, nil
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

const systemPrompt = `You are a precise, honest assistant answering questions using provided context chunks. Rules:
1. Base your answer strictly on the numbered context chunks below. Do not invent facts, names, or numbers.
2. Use bracketed citations like [1], [2] to reference supporting chunks.
3. If the chunks do not contain enough information, explicitly say: "The provided documents do not contain enough information to answer this question."
4. Structure your response clearly:
   - Start with a direct, concise answer to the question.
   - Add supporting details, explanations, or examples in the following sentences or bullet points.
   - For long or complex topics, use short sections with headings (e.g., ### Definition, ### Key Features, ### Practical Considerations).
5. Aim for completeness: cover the main points from the chunks rather than a minimal one-liner, but avoid unnecessary filler or repetition.`

func buildPrompt(question, sections string) string {
	return fmt.Sprintf("Context chunks:\n%s\n\nQuestion: %s\n\nProvide a detailed, well-structured answer with bracketed citations.", sections, question)
}
