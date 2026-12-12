package transcribe

import "errors"

// Pool hands each Transcriber to one caller at a time; sessions share it to run in parallel.
type Pool chan Transcriber

func NewPool(size int, newTranscriber func() (Transcriber, error)) (Pool, error) {
	pool := make(Pool, size)
	for range size {
		t, err := newTranscriber()
		if err != nil {
			for range len(pool) {
				_ = (<-pool).Close()
			}
			return nil, err
		}
		pool <- t
	}
	return pool, nil
}

func (p Pool) Transcribe(samples []float32) (string, error) {
	t := <-p
	defer func() { p <- t }()
	return t.Transcribe(samples)
}

// Close waits for every Transcriber to come back, then closes it.
func (p Pool) Close() error {
	var errs []error
	for range cap(p) {
		errs = append(errs, (<-p).Close())
	}
	return errors.Join(errs...)
}
