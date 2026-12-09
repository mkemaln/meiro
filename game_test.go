package main

import (
	"context"
	"testing"
	"time"

	"github.com/elianiva/meiro/internal/game/recognition"
	"github.com/elianiva/meiro/internal/game/recognition/fake"
	"github.com/elianiva/meiro/internal/lyrics"
	"github.com/elianiva/meiro/youtube"
)

func gameTestApp(t *testing.T, recognizer *fake.Recognizer) *app {
	a := newTestApp(t)
	a.lyricsSource = func(context.Context, lyrics.Query) (lyrics.Result, error) {
		return lyrics.Result{Synced: []lyrics.Line{
			{At: 0, Text: "Singing along to the melody tonight"},
			{At: 2 * time.Second, Text: "Everybody knows the words by heart"},
		}}, nil
	}
	a.game.recognizer = recognizer
	a.queue.setItems([]youtube.MusicItem{
		{VideoID: "game-1", Title: "Game Song One", Artist: "Singer", Duration: "3:20"},
		{VideoID: "game-2", Title: "Game Song Two", Artist: "Singer", Duration: "3:00"},
	})
	a.queue.setIndex(0)
	return a
}

func TestGameSessionAndScoring(t *testing.T) {
	recognizer := &fake.Recognizer{Candidates: []recognition.Candidate{{
		Title: "Game Song One", Artist: "Singer", VideoID: "game-1", Score: 0.95,
	}}}
	a := gameTestApp(t, recognizer)
	tt := open(t, a, "/game")
	mustShow(t, tt, "Sing the lyrics", "10 songs", "20 songs", "Endless", "Start game")

	if err := tt.Click("Start game"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	mustShow(t, tt, "Song 1 of 2", "Attempts: 3", "Singing along to the melody tonight", "Record for 10 seconds")
	if recognizer.Calls != 0 {
		t.Fatalf("recognizer called before recording: %d", recognizer.Calls)
	}

	if err := tt.Click("Record for 10 seconds"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	mustShow(t, tt, "Correct!", "Game Song One", "+100 points")

	recognizer.Candidates = []recognition.Candidate{{Title: "Other Song", Artist: "Nobody", VideoID: "wrong", Score: 0.9}}
	if err := tt.Click("Next song"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	mustShow(t, tt, "Song 2 of 2", "Attempts: 3")
	for _, wantAttempts := range []string{"Attempts: 2", "Attempts: 1"} {
		if err := tt.Click("Record for 10 seconds"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		mustShow(t, tt, wantAttempts, "That's not it. Try again.")
	}
	if err := tt.Click("Record for 10 seconds"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	mustShow(t, tt, "Not quite", "Game Song Two", "-30 points")

	if err := tt.Click("See results"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	mustShow(t, tt, "Session complete", "points", "1. Game Song One", "2. Game Song Two")
	if a.game.view.Peek().Score != 70 || a.game.view.Peek().Correct != 1 || a.game.view.Peek().Failed != 1 {
		t.Fatalf("unexpected score: %+v", a.game.view.Peek())
	}
}

func TestGameRecognitionErrorDoesNotConsumeAttempt(t *testing.T) {
	recognizer := &fake.Recognizer{Err: context.DeadlineExceeded}
	a := gameTestApp(t, recognizer)
	tt := open(t, a, "/game")
	if err := tt.Click("Start game"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Record for 10 seconds"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	mustShow(t, tt, "Recognition is unavailable. Try again.", "Attempts: 3")
	if a.game.view.Peek().Phase != gameReady {
		t.Fatalf("phase = %v, want ready", a.game.view.Peek().Phase)
	}
}

func TestGameAmbiguousResultKeepsAllAttempts(t *testing.T) {
	recognizer := &fake.Recognizer{Candidates: []recognition.Candidate{{
		Title: "Unclear", Artist: "Nobody", VideoID: "unclear", Score: 0.4,
	}}}
	a := gameTestApp(t, recognizer)
	tt := open(t, a, "/game")
	if err := tt.Click("Start game"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Record for 10 seconds"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	mustShow(t, tt, "Not sure. Try again.", "Attempts: 3")
}

func TestGameStartsWithoutQueue(t *testing.T) {
	a := newTestApp(t)
	tt := open(t, a, "/game")
	if err := tt.Click("Start game"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	mustShow(t, tt, "Start a Mix or add songs to your queue first.")
}
