package audio

import (
	"context"
	"errors"
	"time"
)

var ErrUnsupported = errors.New("microphone capture is not available on this platform")

type Recorder interface {
	Available() error
	Record(ctx context.Context, length time.Duration) ([]byte, error)
}

type Fake struct {
	Err  error
	Data []byte
}

func (f Fake) Available() error { return f.Err }

func (f Fake) Record(ctx context.Context, length time.Duration) ([]byte, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(f.Data) > 0 {
		return f.Data, nil
	}
	samples := int(length.Seconds() * 16000)
	return WAV(make([]byte, samples*2), 16000, 1, 16), nil
}
