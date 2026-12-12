package transcribe

import (
	"context"
	"strconv"
	"time"

	"github.com/tuanta7/ekko/internal/audio"
	"github.com/tuanta7/ekko/internal/config"
)

type Session struct {
	ID     string
	cancel context.CancelFunc
	done   chan struct{}
}

func newSession(cancel context.CancelFunc) *Session {
	return &Session{
		ID:     strconv.FormatInt(time.Now().UnixNano(), 10),
		cancel: cancel,
		done:   make(chan struct{}),
	}
}

type job struct {
	id    int64
	chunk audio.Chunk
}

// run feeds frames through the chunker into a queue that one goroutine drains in order.
func (s *Service) run(ctx context.Context, session *Session, pool Pool, frames <-chan audio.Frame, errs <-chan error) {
	queue := make(chan job, config.QueueSize)
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		for j := range queue {
			s.process(session.ID, pool, j)
		}
	}()

	defer func() {
		close(queue)
		<-drained

		s.mu.Lock()
		delete(s.sessions, session.ID)
		s.mu.Unlock()

		s.emitPhase(session.ID, PhaseStopped, "Recording stopped")
		close(session.done)
	}()

	chunker := audio.NewChunker()
	var nextID int64
	enqueue := func(ctx context.Context, chunks []audio.Chunk) {
		for _, chunk := range chunks {
			nextID++
			j := job{id: nextID, chunk: chunk}
			if !chunk.Final {
				// partials are only previews, so drop them rather than fall behind
				select {
				case queue <- j:
				default:
				}
				continue
			}
			select {
			case queue <- j:
			case <-ctx.Done():
				return
			}
		}
	}

	for {
		select {
		case frame, ok := <-frames:
			if !ok {
				enqueue(context.Background(), chunker.Flush())
				return
			}
			enqueue(ctx, chunker.Push(frame))

		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			s.emitError(session.ID, err)
			return

		case <-ctx.Done():
			enqueue(context.Background(), chunker.Flush())
			return
		}
	}
}

func (s *Service) process(sessionID string, pool Pool, j job) {
	s.emitPhase(sessionID, PhaseTranscribing, "")

	text, err := pool.Transcribe(j.chunk.Samples)
	if err != nil {
		s.emitError(sessionID, err)
		return
	}

	if text != "" {
		s.emitTranscript(TranscriptEvent{
			SessionID: sessionID,
			ChunkID:   j.id,
			Text:      text,
			Final:     j.chunk.Final,
			StartMs:   j.chunk.Start.Milliseconds(),
			EndMs:     j.chunk.End.Milliseconds(),
		})
	}

	if j.chunk.Final {
		s.emitPhase(sessionID, PhaseRecording, "")
	}
}
