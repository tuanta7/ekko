package transcribe

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/tuanta7/ekko/internal/audio"
)

type fakeRecorder struct{ frames int }

func (r fakeRecorder) Sources(context.Context) ([]string, error) { return []string{"fake"}, nil }

func (r fakeRecorder) Record(ctx context.Context, _ string) (<-chan audio.Frame, <-chan error, error) {
	frames := make(chan audio.Frame)
	go func() {
		defer close(frames)
		speech := make(audio.Frame, audio.FrameSamples())
		for i := range speech {
			speech[i] = 0.2
		}
		for range r.frames {
			select {
			case frames <- speech:
			case <-ctx.Done():
				return
			}
		}
		if r.frames == 0 {
			<-ctx.Done()
		}
	}()
	return frames, make(chan error), nil
}

type fakeTranscriber struct{}

func (fakeTranscriber) Transcribe([]float32) (string, error) { return "hello", nil }
func (fakeTranscriber) Close() error                         { return nil }

func newFakeTranscriber() (Transcriber, error) { return fakeTranscriber{}, nil }

type recorded struct {
	mu      sync.Mutex
	finals  map[string]int
	stopped chan string
}

func newTestService(r Recorder) (*Service, *recorded) {
	rec := &recorded{finals: map[string]int{}, stopped: make(chan string, 8)}
	s := NewService(r, newFakeTranscriber)
	s.publish = func(name string, data any) {
		switch e := data.(type) {
		case TranscriptEvent:
			if name == EventFinal {
				rec.mu.Lock()
				rec.finals[e.SessionID]++
				rec.mu.Unlock()
			}
		case PhaseEvent:
			if e.Phase == PhaseStopped {
				rec.stopped <- e.SessionID
			}
		}
	}
	return s, rec
}

func TestConcurrentSessionsEachGetFinalTranscript(t *testing.T) {
	s, rec := newTestService(fakeRecorder{frames: 10})

	a, err := s.Start("a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Start("b")
	if err != nil {
		t.Fatal(err)
	}

	for range 2 {
		select {
		case <-rec.stopped:
		case <-time.After(5 * time.Second):
			t.Fatal("sessions did not stop")
		}
	}

	rec.mu.Lock()
	defer rec.mu.Unlock()
	if rec.finals[a] != 1 || rec.finals[b] != 1 {
		t.Fatalf("expected one final per session, got %v", rec.finals)
	}
	if err := s.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
}

func TestStopReturnsImmediately(t *testing.T) {
	s, rec := newTestService(fakeRecorder{})

	id, err := s.Start("a")
	if err != nil {
		t.Fatal(err)
	}

	started := time.Now()
	if err := s.Stop(id); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("Stop() took %s", elapsed)
	}

	select {
	case <-rec.stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("session did not stop")
	}
}
