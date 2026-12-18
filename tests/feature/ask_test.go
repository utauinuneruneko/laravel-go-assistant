package feature_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

const fakeAnswer = "The document says Go supports goroutines. [1]"

func TestAskContinuesConversationWithCookie(t *testing.T) {
	fake := newFakeOllama(t)
	client := askClient(t, fake)
	workspaceID := seedWorkspace(t, client)
	seedChunk(t, client, workspaceID)

	cookieName := conversationCookieName(workspaceID)
	path := askPath(workspaceID)

	first := client.PostJSON(path, map[string]any{"question": "What does the doc say?"}).AssertOK()
	first.AssertJSONPath("data.answer", fakeAnswer)
	first.AssertCookiePresent(cookieName)

	ctx := client.Context()
	conversations, err := db.Table("ask_conversations").WhereEq("workspace_id", workspaceID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if conversations != 1 {
		t.Fatalf("expected one conversation, got %d", conversations)
	}
	messages, err := db.Table("ask_messages").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if messages != 2 {
		t.Fatalf("expected two messages, got %d", messages)
	}

	client.PostJSON(path, map[string]any{"question": "Tell me more"}).AssertOK()

	calls := fake.answerCalls()
	if len(calls) != 2 {
		t.Fatalf("expected two answer calls, got %d", len(calls))
	}

	second := calls[1]
	if len(second) != 4 {
		t.Fatalf("expected system, question, answer and follow-up, got %d messages", len(second))
	}
	if second[0].Role != "system" || second[1].Role != "user" || second[2].Role != "assistant" || second[3].Role != "user" {
		t.Fatalf("unexpected message roles: %+v", second)
	}
	if second[2].Content != fakeAnswer {
		t.Fatalf("expected the previous answer in history, got %q", second[2].Content)
	}

	conversations, err = db.Table("ask_conversations").WhereEq("workspace_id", workspaceID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if conversations != 1 {
		t.Fatalf("expected the conversation to be reused, got %d conversations", conversations)
	}
	if got := fake.lastNumPredict(); got != 600 {
		t.Fatalf("expected the answer to cap num_predict at 600, got %d", got)
	}
}

func TestAskTrimsHistoryToTurnWindow(t *testing.T) {
	fake := newFakeOllama(t)
	client := askClient(t, fake)
	workspaceID := seedWorkspace(t, client)
	seedChunk(t, client, workspaceID)

	conversationID := seedConversation(t, client, workspaceID, "seeded")
	base := time.Now().Add(-time.Hour)
	for turn := 0; turn < 6; turn++ {
		seedTurn(t, client, conversationID, base.Add(time.Duration(turn)*time.Minute),
			fmt.Sprintf("question %d", turn), fmt.Sprintf("answer %d", turn))
	}

	client.WithCookie(conversationCookieName(workspaceID), "seeded").
		PostJSON(askPath(workspaceID), map[string]any{"question": "next question"}).AssertOK()

	calls := fake.answerCalls()
	if len(calls) != 1 {
		t.Fatalf("expected one answer call, got %d", len(calls))
	}

	second := calls[0]
	if len(second) != 12 {
		t.Fatalf("expected system plus five turns plus follow-up, got %d messages", len(second))
	}
	if second[1].Content != "question 1" {
		t.Fatalf("expected the window to start at question 1, got %q", second[1].Content)
	}
}

func TestAskTrimsHistoryByCharacterBudget(t *testing.T) {
	fake := newFakeOllama(t)
	client := askClient(t, fake)
	workspaceID := seedWorkspace(t, client)
	seedChunk(t, client, workspaceID)

	conversationID := seedConversation(t, client, workspaceID, "seeded")
	base := time.Now().Add(-time.Hour)
	for turn := 0; turn < 4; turn++ {
		seedTurn(t, client, conversationID, base.Add(time.Duration(turn)*time.Minute),
			fmt.Sprintf("Q%d-", turn)+strings.Repeat("q", 497),
			fmt.Sprintf("A%d-", turn)+strings.Repeat("a", 1497))
	}

	client.WithCookie(conversationCookieName(workspaceID), "seeded").
		PostJSON(askPath(workspaceID), map[string]any{"question": "next question"}).AssertOK()

	calls := fake.answerCalls()
	if len(calls) != 1 {
		t.Fatalf("expected one answer call, got %d", len(calls))
	}

	second := calls[0]
	if len(second) != 8 {
		t.Fatalf("expected system plus three turns plus follow-up, got %d messages", len(second))
	}
	if !strings.HasPrefix(second[1].Content, "Q1-") {
		t.Fatalf("expected the oldest overflowing turn to be dropped, got %q", second[1].Content[:8])
	}
}

func TestAskFallsBackToTheOriginalQuestionWhenRewriteFails(t *testing.T) {
	fake := newFakeOllama(t)
	client := askClient(t, fake)
	workspaceID := seedWorkspace(t, client)
	seedChunk(t, client, workspaceID)

	path := askPath(workspaceID)
	client.PostJSON(path, map[string]any{"question": "What does the doc say?"}).AssertOK()

	fake.setRewriteFailure(true)
	client.PostJSON(path, map[string]any{"question": "Tell me more"}).AssertOK()

	if input := fake.lastEmbedInput(); input != "Tell me more" {
		t.Fatalf("expected the original question to be embedded, got %q", input)
	}
	if calls := fake.answerCalls(); len(calls) != 2 {
		t.Fatalf("expected the answer to be produced after a failed rewrite, got %d calls", len(calls))
	}
}

func TestDeletingWorkspaceRemovesConversations(t *testing.T) {
	fake := newFakeOllama(t)
	client := askClient(t, fake)
	workspaceID := seedWorkspace(t, client)
	seedChunk(t, client, workspaceID)

	client.PostJSON(askPath(workspaceID), map[string]any{"question": "What does the doc say?"}).AssertOK()

	ctx := client.Context()
	conversationID, err := db.Table("ask_conversations").WhereEq("workspace_id", workspaceID).Value[int64](ctx, "id")
	if err != nil {
		t.Fatal(err)
	}

	client.DeleteJSON(fmt.Sprintf("/api/workspaces/%d", workspaceID), nil).AssertStatus(http.StatusNoContent)

	client.AssertDatabaseMissing("ask_conversations", db.Values{"id": conversationID})
	client.AssertDatabaseMissing("ask_messages", db.Values{"conversation_id": conversationID})
}

func TestPruneConversationsDeletesIdleRows(t *testing.T) {
	fake := newFakeOllama(t)
	client := askClient(t, fake)
	workspaceID := seedWorkspace(t, client)
	seedChunk(t, client, workspaceID)

	conversationID := seedConversation(t, client, workspaceID, "stale")
	if _, err := db.Table("ask_conversations").WhereEq("id", conversationID).Update(client.Context(), db.Values{
		"last_active_at": time.Now().AddDate(0, 0, -40),
	}); err != nil {
		t.Fatal(err)
	}
	seedTurn(t, client, conversationID, time.Now().AddDate(0, 0, -40), "old question", "old answer")

	client.Command("conversations:prune --days=30").AssertSuccessful()

	client.AssertDatabaseMissing("ask_conversations", db.Values{"id": conversationID})
	client.AssertDatabaseMissing("ask_messages", db.Values{"conversation_id": conversationID})
}

func askClient(t *testing.T, fake *fakeOllama) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{
		"OLLAMA_BASE_URL":        fake.server.URL,
		"OLLAMA_TIMEOUT_SECONDS": "5",
		"RAG_EMBED_MODEL":        "test-embed",
		"RAG_CHAT_MODEL":         "test-chat",
		"RAG_HISTORY_MAX_CHARS":  "6000",
		"RAG_REWRITE_TIMEOUT_MS": "2000",
	}))
}

func seedWorkspace(t *testing.T, client *laraveltest.Client) int64 {
	t.Helper()

	workspaceID, err := db.Table("workspaces").InsertGetID(client.Context(), db.Values{"name": "Documentation"})
	if err != nil {
		t.Fatal(err)
	}

	return workspaceID
}

func seedChunk(t *testing.T, client *laraveltest.Client, workspaceID int64) {
	t.Helper()

	ctx := client.Context()
	fileID, err := db.Table("files").InsertGetID(ctx, db.Values{
		"workspace_id": workspaceID,
		"filename":     "guide.txt",
		"size":         128,
		"path":         "uploads/guide.txt",
	})
	if err != nil {
		t.Fatal(err)
	}

	embedding, err := json.Marshal([]float32{1, 0})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Table("chunks").Insert(ctx, db.Values{
		"file_id":        fileID,
		"workspace_id":   workspaceID,
		"chunk_index":    0,
		"content":        "Go supports goroutines.",
		"char_count":     23,
		"embedding_json": string(embedding),
	}); err != nil {
		t.Fatal(err)
	}
}

func seedConversation(t *testing.T, client *laraveltest.Client, workspaceID int64, token string) int64 {
	t.Helper()

	conversationID, err := db.Table("ask_conversations").InsertGetID(client.Context(), db.Values{
		"workspace_id":   workspaceID,
		"session_token":  token,
		"last_active_at": time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}

	return conversationID
}

func seedTurn(t *testing.T, client *laraveltest.Client, conversationID int64, at time.Time, question, answer string) {
	t.Helper()

	ctx := client.Context()
	if err := db.Table("ask_messages").Insert(ctx, db.Values{
		"conversation_id": conversationID,
		"msg_type":        1,
		"content":         question,
		"created_at":      at,
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("ask_messages").Insert(ctx, db.Values{
		"conversation_id": conversationID,
		"msg_type":        2,
		"content":         answer,
		"created_at":      at.Add(time.Second),
	}); err != nil {
		t.Fatal(err)
	}
}

func askPath(workspaceID int64) string {
	return fmt.Sprintf("/api/workspaces/%d/ask", workspaceID)
}

func conversationCookieName(workspaceID int64) string {
	return fmt.Sprintf("rag_conv_%d", workspaceID)
}

type fakeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type fakeOllama struct {
	server        *httptest.Server
	mu            sync.Mutex
	chats         [][]fakeMessage
	embeds        [][]string
	numPredicts   []int
	rewriteFailed bool
}

func newFakeOllama(t *testing.T) *fakeOllama {
	t.Helper()

	fake := &fakeOllama{}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/embed", fake.handleEmbed)
	mux.HandleFunc("/api/chat", fake.handleChat)
	fake.server = httptest.NewServer(mux)
	t.Cleanup(fake.server.Close)

	return fake
}

func (f *fakeOllama) handleEmbed(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Input []string `json:"input"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		return
	}

	f.mu.Lock()
	f.embeds = append(f.embeds, request.Input)
	f.mu.Unlock()

	embeddings := make([][]float32, len(request.Input))
	for i := range embeddings {
		embeddings[i] = []float32{1, 0}
	}

	writeJSON(w, map[string]any{"embeddings": embeddings})
}

func (f *fakeOllama) handleChat(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		return
	}

	var request struct {
		Messages []fakeMessage `json:"messages"`
		Options  struct {
			NumPredict int `json:"num_predict"`
		} `json:"options"`
	}
	if err := json.Unmarshal(body, &request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		return
	}

	f.mu.Lock()
	f.chats = append(f.chats, request.Messages)
	f.numPredicts = append(f.numPredicts, request.Options.NumPredict)
	failed := f.rewriteFailed
	f.mu.Unlock()

	if failed && strings.Contains(string(body), "Standalone search query:") {
		http.Error(w, "rewrite unavailable", http.StatusInternalServerError)

		return
	}

	if strings.Contains(string(body), "Context chunks:") {
		writeJSON(w, map[string]any{"message": fakeMessage{Role: "assistant", Content: fakeAnswer}})

		return
	}

	writeJSON(w, map[string]any{"message": fakeMessage{Role: "assistant", Content: "rewritten standalone question"}})
}

func (f *fakeOllama) setRewriteFailure(fail bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.rewriteFailed = fail
}

func (f *fakeOllama) answerCalls() [][]fakeMessage {
	f.mu.Lock()
	defer f.mu.Unlock()

	calls := make([][]fakeMessage, 0, len(f.chats))
	for _, chat := range f.chats {
		if len(chat) == 0 {
			continue
		}
		if strings.Contains(chat[len(chat)-1].Content, "Context chunks:") {
			calls = append(calls, chat)
		}
	}

	return calls
}

func (f *fakeOllama) lastNumPredict() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	if len(f.numPredicts) == 0 {
		return 0
	}

	return f.numPredicts[len(f.numPredicts)-1]
}

func (f *fakeOllama) lastEmbedInput() string {
	f.mu.Lock()
	defer f.mu.Unlock()

	if len(f.embeds) == 0 || len(f.embeds[len(f.embeds)-1]) == 0 {
		return ""
	}

	return f.embeds[len(f.embeds)-1][0]
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
