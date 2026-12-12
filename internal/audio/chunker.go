package audio

import "github.com/tuanta7/ekko/internal/config"

// Chunker turns frames into speech chunks: partials while speech goes on, a final when it ends.
type Chunker struct {
	cursor      int64
	inSpeech    bool
	speechStart int64
	speech      []float32
	preRoll     []float32
	silence     int
	voiced      int
	lastPartial int
}

func NewChunker() *Chunker {
	return &Chunker{}
}

func (c *Chunker) Push(frame []float32) []Chunk {
	if len(frame) == 0 {
		return nil
	}

	start := c.cursor
	c.cursor += int64(len(frame))

	if isSpeech(frame) {
		return c.pushSpeech(frame, start)
	}
	return c.pushSilence(frame)
}

func (c *Chunker) Flush() []Chunk {
	if !c.inSpeech {
		return nil
	}

	chunk, ok := c.final(0)
	c.reset(nil)
	if !ok {
		return nil
	}
	return []Chunk{chunk}
}

func (c *Chunker) pushSpeech(frame []float32, start int64) []Chunk {
	if !c.inSpeech {
		c.inSpeech = true
		c.speechStart = start - int64(len(c.preRoll))
		c.speech = append([]float32(nil), c.preRoll...)
	}

	c.speech = append(c.speech, frame...)
	c.voiced += len(frame)
	c.silence = 0

	var chunks []Chunk
	if c.partialDue() {
		chunks = append(chunks, c.partial())
		c.lastPartial = len(c.speech)
	}

	if duration(len(c.speech)) >= config.MaxChunk {
		chunk, ok := c.final(0)
		c.reset(tail(chunk.Samples, samples(config.Overlap)))
		if ok {
			chunks = append(chunks, chunk)
		}
	}

	return chunks
}

func (c *Chunker) pushSilence(frame []float32) []Chunk {
	if !c.inSpeech {
		c.preRoll = tail(append(c.preRoll, frame...), samples(config.SpeechPad))
		return nil
	}

	c.speech = append(c.speech, frame...)
	c.silence += len(frame)

	if duration(c.silence) < config.SilenceToFinal {
		return nil
	}

	chunk, ok := c.final(max(c.silence-samples(config.SpeechPad), 0))
	c.reset(tail(c.speech, samples(config.SpeechPad)))
	if !ok {
		return nil
	}
	return []Chunk{chunk}
}

func (c *Chunker) partialDue() bool {
	return len(c.speech) > 0 &&
		duration(c.voiced) >= config.MinSpeech &&
		duration(len(c.speech)-c.lastPartial) >= config.PartialInterval
}

func (c *Chunker) partial() Chunk {
	offset := max(len(c.speech)-samples(config.PartialWindow), 0)
	buf := append([]float32(nil), c.speech[offset:]...)
	start := c.speechStart + int64(offset)

	return Chunk{
		Samples: buf,
		Start:   duration(start),
		End:     duration(start + int64(len(buf))),
	}
}

func (c *Chunker) final(dropTail int) (Chunk, bool) {
	if duration(c.voiced) < config.MinSpeech {
		return Chunk{}, false
	}

	buf := append([]float32(nil), c.speech[:max(len(c.speech)-dropTail, 0)]...)
	return Chunk{
		Samples: buf,
		Start:   duration(c.speechStart),
		End:     duration(c.speechStart + int64(len(buf))),
		Final:   true,
	}, true
}

func (c *Chunker) reset(preRoll []float32) {
	*c = Chunker{cursor: c.cursor, preRoll: preRoll}
}
