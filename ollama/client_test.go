package ollama

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestEmbedWithEmptyInputsDoesNotSendRequest(t *testing.T) {
	var hits atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	vectors, err := client.Embed(t.Context(), "nomic-embed-text", nil)
	if err != nil {
		t.Fatal(err)
	}
	if vectors != nil {
		t.Fatalf("Embed() = %#v, want nil", vectors)
	}
	if hits.Load() != 0 {
		t.Fatalf("request count = %d, want 0", hits.Load())
	}
}

func TestEmbedModernEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embed" {
			t.Errorf("path = %q, want /api/embed", r.URL.Path)
		}

		var request embedRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}
		if request.Model != "nomic-embed-text" || !reflect.DeepEqual(request.Input, []string{"first", "second"}) {
			t.Errorf("request = %#v", request)
		}

		writeJSON(t, w, embedResponse{Embeddings: [][]float32{{1, 2}, {3, 4}}})
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	got, err := client.Embed(t.Context(), "nomic-embed-text", []string{"first", "second"})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]float32{{1, 2}, {3, 4}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Embed() = %#v, want %#v", got, want)
	}
}

func TestEmbedRejectsMismatchedVectorCount(t *testing.T) {
	var hits atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		writeJSON(t, w, embedResponse{Embeddings: [][]float32{{1, 2}}})
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	if _, err := client.Embed(t.Context(), "nomic-embed-text", []string{"first", "second"}); err == nil {
		t.Fatal("Embed() error = nil, want vector count error")
	}
	if hits.Load() != 1 {
		t.Fatalf("request count = %d, want 1", hits.Load())
	}
}

func TestEmbedFallsBackToLegacyEndpoint(t *testing.T) {
	var modernHits atomic.Int64
	var legacyHits atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/embed":
			modernHits.Add(1)
			http.NotFound(w, r)
		case "/api/embeddings":
			legacyHits.Add(1)
			var request legacyEmbedRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode request: %v", err)
				return
			}

			vector := []float32{1}
			if request.Prompt == "second" {
				vector = []float32{2}
			}
			writeJSON(t, w, legacyEmbedResponse{Embedding: vector})
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	got, err := client.Embed(t.Context(), "nomic-embed-text", []string{"first", "second"})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]float32{{1}, {2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Embed() = %#v, want %#v", got, want)
	}
	if modernHits.Load() != 1 {
		t.Fatalf("modern request count = %d, want 1", modernHits.Load())
	}
	if legacyHits.Load() != 2 {
		t.Fatalf("legacy request count = %d, want 2", legacyHits.Load())
	}
}

func TestEmbedRetriesServerErrors(t *testing.T) {
	var hits atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			http.Error(w, "temporary failure", http.StatusInternalServerError)
			return
		}
		writeJSON(t, w, embedResponse{Embeddings: [][]float32{{1, 2}}})
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	got, err := client.Embed(t.Context(), "nomic-embed-text", []string{"input"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, [][]float32{{1, 2}}) {
		t.Fatalf("Embed() = %#v", got)
	}
	if hits.Load() != 2 {
		t.Fatalf("request count = %d, want 2", hits.Load())
	}
}

func TestEmbedDoesNotRetryClientErrors(t *testing.T) {
	var hits atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	if _, err := client.Embed(t.Context(), "nomic-embed-text", []string{"input"}); err == nil {
		t.Fatal("Embed() error = nil, want HTTP error")
	}
	if hits.Load() != 1 {
		t.Fatalf("request count = %d, want 1", hits.Load())
	}
}

func TestEmbedExplainsUnsupportedModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "model does not support embeddings", http.StatusBadRequest)
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	_, err := client.Embed(t.Context(), "unsupported", []string{"input"})
	if err == nil || !strings.Contains(err.Error(), "ollama pull nomic-embed-text") {
		t.Fatalf("Embed() error = %v, want embedding model guidance", err)
	}
}

func TestChat(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Errorf("path = %q, want /api/chat", r.URL.Path)
		}

		var request chatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}
		if request.Model != "qwen2.5:0.5b" || request.Stream {
			t.Errorf("request = %#v", request)
		}

		writeJSON(t, w, chatResponse{Message: ChatMessage{Role: "assistant", Content: "  answer\n"}})
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	answer, err := client.Chat(t.Context(), "qwen2.5:0.5b", []ChatMessage{{Role: "user", Content: "question"}})
	if err != nil {
		t.Fatal(err)
	}
	if answer != "answer" {
		t.Fatalf("Chat() = %q, want answer", answer)
	}
}

func TestChatRejectsEmptyAnswer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, chatResponse{Message: ChatMessage{Role: "assistant", Content: "  "}})
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second)
	if _, err := client.Chat(t.Context(), "qwen2.5:0.5b", []ChatMessage{{Role: "user", Content: "question"}}); err == nil {
		t.Fatal("Chat() error = nil, want empty response error")
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("encode response: %v", err)
	}
}
