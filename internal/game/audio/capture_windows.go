//go:build windows

package audio

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/gen2brain/wasapi"
)

const captureRate = 16000

type WASAPI struct{}

func (WASAPI) Available() error {
	devices, err := wasapi.Devices(wasapi.Capture, wasapi.StateActive)
	if err != nil {
		return err
	}
	if len(devices) == 0 {
		return errors.New("no active microphone found")
	}
	return nil
}

func (WASAPI) Record(ctx context.Context, length time.Duration) ([]byte, error) {
	if length <= 0 {
		length = 10 * time.Second
	}
	stream, err := wasapi.OpenCapture("", wasapi.Config{
		Rate:     captureRate,
		Channels: 1,
		Format:   wasapi.S16,
	})
	if err != nil {
		return nil, err
	}
	defer stream.Close()

	var pcm bytes.Buffer
	chunk := make([]byte, captureRate/5)
	deadline := time.Now().Add(length)
	for time.Now().Before(deadline) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := stream.Read(chunk)
		if n > 0 {
			pcm.Write(chunk[:n])
		}
		if err != nil {
			return nil, err
		}
	}
	return WAV(pcm.Bytes(), captureRate, 1, 16), nil
}
