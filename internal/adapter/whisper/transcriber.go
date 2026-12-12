package whisper

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ggerganov/whisper.cpp/bindings/go/pkg/whisper"
	"github.com/tuanta7/ekko/internal/config"
)

func ModelPath() string {
	name := os.Getenv("EKKO_MODEL")
	if name == "" {
		name = config.DefaultModel
	}

	file := "ggml-" + name + ".bin"
	installed := filepath.Join("/usr/share/ekko/ggml", file)
	if _, err := os.Stat(installed); err == nil {
		return installed
	}
	return filepath.Join("assets/ggml", file)
}

// Transcriber is not safe for concurrent use: the binding shares one native state per model.
type Transcriber struct {
	model whisper.Model
}

func New(path string) (*Transcriber, error) {
	model, err := whisper.New(path)
	if err != nil {
		return nil, err
	}
	return &Transcriber{model: model}, nil
}

func (t *Transcriber) Close() error {
	return t.model.Close()
}

func (t *Transcriber) Transcribe(samples []float32) (string, error) {
	if len(samples) == 0 {
		return "", nil
	}

	ctx, err := t.model.NewContext()
	if err != nil {
		return "", err
	}
	ctx.SetThreads(uint(max(runtime.NumCPU()/config.WorkerCount, 1)))

	if err := ctx.Process(samples, nil, nil, nil); err != nil {
		return "", err
	}

	var parts []string
	for {
		segment, err := ctx.NextSegment()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		if text := strings.TrimSpace(segment.Text); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " "), nil
}
