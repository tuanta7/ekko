package config

import "time"

const (
	SampleRate    = 16000
	FrameDuration = 100 * time.Millisecond
	BufferSeconds = 30

	MinSpeech       = 250 * time.Millisecond
	SilenceToFinal  = 700 * time.Millisecond
	SpeechPad       = 300 * time.Millisecond
	Overlap         = 500 * time.Millisecond
	PartialWindow   = 5 * time.Second
	PartialInterval = 2 * time.Second
	MaxChunk        = 8 * time.Second
	EnergyThreshold = 0.01

	QueueSize    = 4
	WorkerCount  = 2
	DefaultModel = "tiny.en-q5_1"
)
