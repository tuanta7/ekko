package ffmpeg

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os/exec"
	"strings"
	"time"

	"github.com/tuanta7/ekko/internal/audio"
	"github.com/tuanta7/ekko/internal/config"
)

// Sources and inputArgs are per-OS: see recorder_darwin.go and recorder_linux.go.
type Recorder struct{}

func NewRecorder() *Recorder {
	return &Recorder{}
}

func (r *Recorder) Record(ctx context.Context, source string) (<-chan audio.Frame, <-chan error, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return nil, nil, errors.New("audio source is required")
	}

	args := append([]string{"-hide_banner", "-loglevel", "error"}, inputArgs(source)...)
	args = append(args, "-ac", "1", "-ar", fmt.Sprint(config.SampleRate), "-f", "f32le", "pipe:1")
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}

	frames := make(chan audio.Frame, config.BufferSeconds*time.Second/config.FrameDuration)
	errs := make(chan error, 1)

	go func() {
		defer close(frames)
		defer close(errs)

		readErr := readFrames(ctx, stdout, frames, audio.FrameSamples())
		if readErr != nil && !errors.Is(readErr, context.Canceled) {
			_ = cmd.Process.Kill()
		}
		waitErr := cmd.Wait()

		switch {
		case ctx.Err() != nil:
		case readErr != nil:
			errs <- readErr
		case waitErr != nil:
			if msg := strings.TrimSpace(stderr.String()); msg != "" {
				waitErr = fmt.Errorf("ffmpeg failed: %w: %s", waitErr, msg)
			}
			errs <- waitErr
		}
	}()

	return frames, errs, nil
}

// readFrames cuts the continuous f32le stream into fixed-size frames.
func readFrames(ctx context.Context, r io.Reader, frames chan<- audio.Frame, size int) error {
	buf := make([]byte, size*4)
	for {
		if _, err := io.ReadFull(r, buf); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				return nil
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}

		frame := make(audio.Frame, size)
		for i := range frame {
			frame[i] = math.Float32frombits(binary.LittleEndian.Uint32(buf[i*4:]))
		}

		select {
		case frames <- frame:
		case <-ctx.Done():
			return ctx.Err()
		default:
			return errors.New("audio recorder buffer is full")
		}
	}
}
