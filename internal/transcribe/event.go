package transcribe

const (
	EventPhase   = "session:phase"   // on start, when a chunk begins transcribing, after a final chunk, and when the session stops
	EventPartial = "session:partial" // after a partial chunk is transcribed to non-empty text
	EventFinal   = "session:final"   // after a final chunk is transcribed to non-empty text
	EventError   = "session:error"   // when the recorder fails or a chunk fails to transcribe
)

type Phase string

const (
	PhaseRecording    Phase = "recording"
	PhaseTranscribing Phase = "transcribing"
	PhaseStopped      Phase = "stopped"
)

type PhaseEvent struct {
	SessionID string `json:"sessionID"`
	Phase     Phase  `json:"phase"`
	Message   string `json:"message"`
}

type TranscriptEvent struct {
	SessionID string `json:"sessionID"`
	ChunkID   int64  `json:"chunkID"`
	Text      string `json:"text"`
	Final     bool   `json:"final"`
	StartMs   int64  `json:"startMs"`
	EndMs     int64  `json:"endMs"`
}

type ErrorEvent struct {
	SessionID string `json:"sessionID"`
	Message   string `json:"message"`
}

func (s *Service) emitPhase(sessionID string, phase Phase, message string) {
	s.publish(EventPhase, PhaseEvent{SessionID: sessionID, Phase: phase, Message: message})
}

func (s *Service) emitTranscript(event TranscriptEvent) {
	if event.Final {
		s.publish(EventFinal, event)
		return
	}
	s.publish(EventPartial, event)
}

func (s *Service) emitError(sessionID string, err error) {
	if err != nil {
		s.publish(EventError, ErrorEvent{SessionID: sessionID, Message: err.Error()})
	}
}
