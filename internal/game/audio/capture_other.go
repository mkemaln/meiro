//go:build !windows

package audio

import (
	"context"
	"time"
)

type WASAPI struct{}

func (WASAPI) Available() error { return ErrUnsupported }

func (WASAPI) Record(ctx context.Context, length time.Duration) ([]byte, error) {
	return nil, ErrUnsupported
}
