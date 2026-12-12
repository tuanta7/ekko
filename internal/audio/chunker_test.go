package audio

import (
	"testing"
	"time"
)

func TestChunkerFinalizesAfterSilence(t *testing.T) {
	c := NewChunker()

	push(c, 3, 0)
	push(c, 10, 0.2)
	chunks := push(c, 7, 0)

	if len(chunks) != 1 || !chunks[0].Final {
		t.Fatalf("expected one final chunk, got %#v", chunks)
	}
	if chunks[0].Start != 0 {
		t.Fatalf("expected pre-roll from t=0, got %s", chunks[0].Start)
	}
	if chunks[0].End != 1600*time.Millisecond {
		t.Fatalf("expected trailing silence trimmed to speech pad, got end %s", chunks[0].End)
	}
}

func TestChunkerDiscardsShortNoise(t *testing.T) {
	c := NewChunker()

	push(c, 1, 0.2)
	if chunks := push(c, 7, 0); len(chunks) != 0 {
		t.Fatalf("expected no chunks, got %d", len(chunks))
	}
}

func TestChunkerEmitsPartialThenFinal(t *testing.T) {
	c := NewChunker()

	chunks := push(c, 20, 0.2)
	if len(chunks) != 1 || chunks[0].Final {
		t.Fatalf("expected one partial chunk, got %#v", chunks)
	}

	chunks = push(c, 7, 0)
	if len(chunks) != 1 || !chunks[0].Final {
		t.Fatalf("expected one final chunk, got %#v", chunks)
	}
}

func TestChunkerKeepsOverlapAfterMaxChunk(t *testing.T) {
	c := NewChunker()

	finals := onlyFinal(push(c, 80, 0.2))
	if len(finals) != 1 {
		t.Fatalf("expected one max-length final chunk, got %d", len(finals))
	}

	push(c, 3, 0.2)
	chunks := c.Flush()
	if len(chunks) != 1 {
		t.Fatalf("expected one flushed chunk, got %d", len(chunks))
	}
	if chunks[0].Start != 7500*time.Millisecond {
		t.Fatalf("expected 500ms overlap from t=7.5s, got %s", chunks[0].Start)
	}
	if len(chunks[0].Samples) != samples(800*time.Millisecond) {
		t.Fatalf("expected overlap plus new speech, got %d samples", len(chunks[0].Samples))
	}
}

func push(c *Chunker, count int, amplitude float32) []Chunk {
	frame := make([]float32, FrameSamples())
	for i := range frame {
		frame[i] = amplitude
	}

	var chunks []Chunk
	for range count {
		chunks = append(chunks, c.Push(frame)...)
	}
	return chunks
}

func onlyFinal(chunks []Chunk) []Chunk {
	var finals []Chunk
	for _, chunk := range chunks {
		if chunk.Final {
			finals = append(finals, chunk)
		}
	}
	return finals
}
