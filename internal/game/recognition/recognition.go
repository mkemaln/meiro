package recognition

import (
	"context"
	"strings"
	"unicode"
)

type Candidate struct {
	Title   string
	Artist  string
	VideoID string
	Score   float64
}

type Recognizer interface {
	Recognize(ctx context.Context, wav []byte) ([]Candidate, error)
}

type Target struct {
	Title   string
	Artist  string
	VideoID string
}

type Verdict int

const (
	NoMatch Verdict = iota
	Correct
	Incorrect
	Ambiguous
)

func (v Verdict) String() string {
	switch v {
	case Correct:
		return "correct"
	case Incorrect:
		return "incorrect"
	case Ambiguous:
		return "ambiguous"
	default:
		return "no match"
	}
}

type Match struct {
	Verdict   Verdict
	Candidate Candidate
}

const minConfidence = 0.6

func Validate(candidates []Candidate, target Target) Match {
	var best Candidate
	found := false
	for _, c := range candidates {
		if !found || c.Score > best.Score {
			best, found = c, true
		}
	}
	if !found {
		return Match{}
	}
	if best.Score < minConfidence {
		return Match{Verdict: Ambiguous, Candidate: best}
	}
	if matches(best, target) {
		return Match{Verdict: Correct, Candidate: best}
	}
	return Match{Verdict: Incorrect, Candidate: best}
}

func matches(c Candidate, t Target) bool {
	if c.VideoID != "" && t.VideoID != "" {
		return c.VideoID == t.VideoID
	}
	title := Normalize(c.Title)
	if title == "" || title != Normalize(t.Title) {
		return false
	}
	if c.Artist == "" || t.Artist == "" {
		return true
	}
	return Normalize(c.Artist) == Normalize(t.Artist)
}

func Normalize(s string) string {
	s = strings.ToLower(s)
	for _, tag := range []string{"official music video", "official video", "official audio", "with lyrics", "lyrics", "remastered", "live", "cover", "audio"} {
		s = strings.ReplaceAll(s, tag, " ")
	}
	var b strings.Builder
	space := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteRune(r)
			space = false
		default:
			space = true
		}
	}
	return b.String()
}
