package transcribe

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/tuanta7/ekko/internal/audio"
	"github.com/tuanta7/ekko/internal/config"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type Recorder interface {
	Sources(ctx context.Context) ([]string, error)
	Record(ctx context.Context, source string) (<-chan audio.Frame, <-chan error, error)
}

type Transcriber interface {
	Transcribe(samples []float32) (string, error)
	Close() error
}

type Service struct {
	recorder       Recorder
	newTranscriber func() (Transcriber, error)
	ctx            context.Context
	publish        func(name string, data any)

	mu       sync.Mutex
	pool     Pool
	sessions map[string]*Session
}

var (
	_ application.ServiceStartup  = (*Service)(nil)
	_ application.ServiceShutdown = (*Service)(nil)
)

func NewService(recorder Recorder, newTranscriber func() (Transcriber, error)) *Service {
	return &Service{
		recorder:       recorder,
		newTranscriber: newTranscriber,
		ctx:            context.Background(),
		publish:        func(string, any) {},
		sessions:       make(map[string]*Session),
	}
}

func (s *Service) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	app := application.Get()
	s.ctx = ctx
	s.publish = func(name string, data any) { app.Event.Emit(name, data) }
	return nil
}

func (s *Service) ServiceShutdown() error {
	s.mu.Lock()
	sessions := make([]*Session, 0, len(s.sessions))
	for _, session := range s.sessions {
		sessions = append(sessions, session)
	}
	s.mu.Unlock()

	for _, session := range sessions {
		session.cancel()
		<-session.done
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pool == nil {
		return nil
	}
	err := s.pool.Close()
	s.pool = nil
	return err
}

func (s *Service) Sources() ([]string, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 3*time.Second)
	defer cancel()
	return s.recorder.Sources(ctx)
}

func (s *Service) Start(source string) (string, error) {
	pool, err := s.loadPool()
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithCancel(s.ctx)
	frames, errs, err := s.recorder.Record(ctx, source)
	if err != nil {
		cancel()
		return "", err
	}

	session := newSession(cancel)
	s.mu.Lock()
	s.sessions[session.ID] = session
	s.mu.Unlock()

	s.emitPhase(session.ID, PhaseRecording, "Recording started")
	go s.run(ctx, session, pool, frames, errs)
	return session.ID, nil
}

func (s *Service) Stop(sessionID string) error {
	s.mu.Lock()
	session, ok := s.sessions[sessionID]
	s.mu.Unlock()
	if !ok {
		return errors.New("transcription session not found")
	}

	session.cancel()
	return nil
}

func (s *Service) loadPool() (Pool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.pool != nil {
		return s.pool, nil
	}
	pool, err := NewPool(config.WorkerCount, s.newTranscriber)
	if err != nil {
		return nil, err
	}
	s.pool = pool
	return pool, nil
}
