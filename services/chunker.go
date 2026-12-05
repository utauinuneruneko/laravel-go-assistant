package services

import (
	"strings"
	"unicode/utf8"
)

type Chunker struct {
	ChunkSize int
	Overlap   int
	MaxChunks int
}

func NewChunker(size, overlap, maxChunks int) *Chunker {
	if size <= 0 {
		size = 800
	}
	if overlap < 0 {
		overlap = size / 8
	}
	if maxChunks <= 0 {
		maxChunks = 500
	}

	return &Chunker{ChunkSize: size, Overlap: overlap, MaxChunks: maxChunks}
}

var normalizer = strings.NewReplacer(
	"\r\n", "\n",
	"\r", "\n",
	"\n\n\n", "\n\n",
)

func (c *Chunker) Split(text string) []string {
	text = normalize(text)
	if text == "" {
		return nil
	}

	runes := []rune(text)
	if len(runes) <= c.ChunkSize {
		return []string{text}
	}

	var chunks []string
	for start := 0; start < len(runes) && len(chunks) < c.MaxChunks; {
		end := min(start+c.ChunkSize, len(runes))
		cut := chunkEnd(runes[:end], c.ChunkSize)
		if cut <= start {
			cut = end
		}

		piece := strings.TrimSpace(string(runes[start:cut]))
		if piece != "" {
			chunks = append(chunks, piece)
		}

		next := cut - c.Overlap
		if next <= start {
			next = cut
		}
		start = next
	}

	return chunks
}

func normalize(text string) string {
	for {
		next := normalizer.Replace(text)
		if next == text {
			return strings.TrimSpace(text)
		}
		text = next
	}
}

func chunkEnd(runes []rune, max int) int {
	cut := min(max, len(runes))
	if cut == len(runes) {
		return cut
	}

	tailStart := len(runes) / 2
	if cut/2 > tailStart {
		tailStart = cut / 2
	}

	for i := cut - 1; i >= tailStart; i-- {
		if isBoundary(runes[i]) {
			return i + 1
		}
	}

	return cut
}

func isBoundary(r rune) bool {
	switch r {
	case '\n', '。', '！', '？', '!', '?', '.', ';', '；':
		return true
	}
	return false
}

func RuneLen(s string) int {
	return utf8.RuneCountInString(s)
}
