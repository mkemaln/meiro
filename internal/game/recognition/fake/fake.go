package fake

import (
	"context"

	"github.com/elianiva/meiro/internal/game/recognition"
)

type Recognizer struct {
	Candidates []recognition.Candidate
	Err        error
	Calls      int
}

func (r *Recognizer) Recognize(ctx context.Context, wav []byte) ([]recognition.Candidate, error) {
	r.Calls++
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return r.Candidates, r.Err
}
