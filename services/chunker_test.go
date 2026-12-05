package services

import (
	"reflect"
	"testing"
	"unicode/utf8"
)

func TestChunkerSplitNormalizesText(t *testing.T) {
	chunker := NewChunker(100, 0, 10)
	got := chunker.Split("  alpha\r\n\r\n\r\nbeta  ")
	want := []string{"alpha\n\nbeta"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Split() = %#v, want %#v", got, want)
	}
}

func TestChunkerSplitReturnsNilForWhitespace(t *testing.T) {
	chunker := NewChunker(4, 1, 10)
	if got := chunker.Split(" \n\r\n "); got != nil {
		t.Fatalf("Split() = %#v, want nil", got)
	}
}

func TestChunkerSplitDoesNotBreakCJKRunes(t *testing.T) {
	chunker := NewChunker(4, 1, 10)
	got := chunker.Split("一二三四五六")
	if len(got) == 0 {
		t.Fatal("Split() returned no chunks")
	}
	if got[0] != "一二三四" {
		t.Fatalf("first chunk = %q, want %q", got[0], "一二三四")
	}

	for _, chunk := range got {
		if !utf8.ValidString(chunk) {
			t.Fatalf("chunk is not valid UTF-8: %q", chunk)
		}
		if RuneLen(chunk) > 4 {
			t.Fatalf("chunk %q contains %d runes, want at most 4", chunk, RuneLen(chunk))
		}
	}
}

func TestChunkerSplitHonorsMaxChunks(t *testing.T) {
	chunker := NewChunker(2, 0, 2)
	got := chunker.Split("abcdefgh")
	want := []string{"ab", "cd"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Split() = %#v, want %#v", got, want)
	}
}

func TestNewChunkerDefaults(t *testing.T) {
	chunker := NewChunker(0, -1, 0)
	if chunker.ChunkSize != 800 || chunker.Overlap != 100 || chunker.MaxChunks != 500 {
		t.Fatalf("NewChunker() = %#v, want size 800, overlap 100, max chunks 500", chunker)
	}

	zeroOverlap := NewChunker(10, 0, 100)
	if zeroOverlap.Overlap != 0 {
		t.Fatalf("Overlap = %d, want explicit zero overlap to be preserved", zeroOverlap.Overlap)
	}
}

func TestChunkEndPrefersNaturalBoundary(t *testing.T) {
	runes := []rune("aaaa。bbbb")
	if got := chunkEnd(runes, 6); got != 5 {
		t.Fatalf("chunkEnd() = %d, want 5", got)
	}
}

func TestRuneLen(t *testing.T) {
	if got := RuneLen("你好a"); got != 3 {
		t.Fatalf("RuneLen() = %d, want 3", got)
	}
}
