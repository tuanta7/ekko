# audio

Turns a stream of frames into speech chunks for whisper, using an RMS energy
threshold (not linguistic VAD: loud music or clicks also count as speech).

```text
Recorder (ffmpeg) -> Frame (100 ms, 1,600 samples @ 16 kHz)
  -> Chunker.Push -> partial Chunk while speech goes on
                  -> final Chunk after silence, at MaxChunk, or on Flush
  -> Pool (whisper)
```

Call `Push` for each frame in order and `Flush` when the stream ends. One
`Chunker` per stream; it is not safe for concurrent use. All tuning values live
in `internal/config`.

| Term | Meaning |
|---|---|
| **Frame** | 100 ms of mono `f32le` PCM. A whole frame is classified as speech or silence. |
| **Speech frame** | RMS ≥ `EnergyThreshold` (0.01). |
| **Utterance** | Buffer from the first speech frame until sustained silence, `MaxChunk`, or `Flush`. |
| **Pre-roll** | Up to `SpeechPad` (300 ms) of idle audio prepended when speech starts. |
| **Partial** | Latest `PartialWindow` (5 s) of the utterance, emitted every `PartialInterval` (2 s). `Final == false`. |
| **Final** | The whole utterance. Needs at least `MinSpeech` (250 ms) of speech frames, or it is dropped as noise. |
| **Silence final** | After `SilenceToFinal` (700 ms) of silence; trailing silence is trimmed to `SpeechPad`. |
| **Forced final** | At `MaxChunk` (8 s); the last `Overlap` (500 ms) carries into the next utterance. |
| **Start / End** | Offsets from the start of the stream, not wall-clock time. |

Timing is checked on frame boundaries: with 100 ms frames, `MinSpeech` of
250 ms is met by three speech frames.
