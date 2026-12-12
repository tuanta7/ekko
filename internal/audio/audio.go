package audio

import (
	"math"
	"time"

	"github.com/tuanta7/ekko/internal/config"
	"golang.org/x/exp/constraints"
)

type Frame []float32

type Chunk struct {
	Samples []float32
	Start   time.Duration
	End     time.Duration
	Final   bool
}

func duration[T constraints.Integer](samples T) time.Duration {
	return time.Duration(float64(samples) / config.SampleRate * float64(time.Second))
}

func samples(d time.Duration) int {
	return int(d.Seconds() * config.SampleRate)
}

func FrameSamples() int {
	return samples(config.FrameDuration)
}

func isSpeech(frame []float32) bool {
	if len(frame) == 0 {
		return false
	}
	var sum float64
	for _, s := range frame {
		sum += float64(s * s)
	}
	return math.Sqrt(sum/float64(len(frame))) >= config.EnergyThreshold
}

func tail(buf []float32, n int) []float32 {
	if n <= 0 || len(buf) == 0 {
		return nil
	}
	return append([]float32(nil), buf[max(len(buf)-n, 0):]...)
}
