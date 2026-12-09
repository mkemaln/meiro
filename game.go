package main

import (
	"context"
	"os"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/elianiva/meiro/internal/game/audio"
	gamelyrics "github.com/elianiva/meiro/internal/game/lyrics"
	"github.com/elianiva/meiro/internal/game/recognition"
	"github.com/elianiva/meiro/internal/game/recognition/acrcloud"
	"github.com/elianiva/meiro/internal/game/round"
	"github.com/elianiva/meiro/internal/game/scoring"
	gamesession "github.com/elianiva/meiro/internal/game/session"
	"github.com/elianiva/meiro/m3"
	"github.com/elianiva/meiro/youtube"
)

type gamePhase int

const (
	gameSetup gamePhase = iota
	gamePreparing
	gameReady
	gameRecording
	gameRecognizing
	gameResult
	gameSummary
)

type gameRoundResult struct {
	Title   string
	Artist  string
	VideoID string
	Verdict recognition.Verdict
	Points  int
}

type gameSnapshot struct {
	Phase       gamePhase
	Rev         int
	Length      int
	Round       int
	Total       int
	Excerpt     string
	Target      gamesession.Entry
	Attempts    int
	Message     string
	Result      gameRoundResult
	Score       int
	Correct     int
	Failed      int
	Skipped     int
	MicError    string
	Provider    string
	Recognizing bool
}

type gameKey struct {
	phase   gamePhase
	rev     int
	length  int
	entries int
}

type gameState struct {
	view          *ui.Signal[gameSnapshot]
	length        *ui.Signal[int]
	history       *ui.Signal[[]gameRoundResult]
	session       *gamesession.Session
	round         *round.Round
	recognizer    recognition.Recognizer
	recorder      audio.Recorder
	prepTask      task
	recordTask    task
	recognizeTask task
}

type demoRecognizer struct {
	target func() gamesession.Entry
}

func (r demoRecognizer) Recognize(ctx context.Context, wav []byte) ([]recognition.Candidate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(wav) == 0 {
		return nil, nil
	}
	entry := r.target()
	return []recognition.Candidate{{
		Title:   entry.Title,
		Artist:  entry.Artist,
		VideoID: entry.VideoID,
		Score:   0.95,
	}}, nil
}

func newGameAppState(a *app) gameState {
	return newGameState(func() gamesession.Entry { return a.game.view.Peek().Target })
}

func newGameState(target func() gamesession.Entry) gameState {
	provider := "Demo recognition: any clear recording counts as a match."
	var recognizer recognition.Recognizer = demoRecognizer{target: target}
	host, key, secret := os.Getenv("MEIRO_ACRCLOUD_HOST"), os.Getenv("MEIRO_ACRCLOUD_KEY"), os.Getenv("MEIRO_ACRCLOUD_SECRET")
	if host != "" && key != "" && secret != "" {
		if r, err := acrcloud.New(acrcloud.Config{Host: host, AccessKey: key, AccessSecret: secret}); err == nil {
			recognizer = r
			provider = "ACRCloud humming recognition"
		}
	}
	return gameState{
		view:       ui.NewSignal(gameSnapshot{Phase: gameSetup, Length: 10, Attempts: 3, Provider: provider}),
		length:     ui.NewSignal(0),
		history:    ui.NewSignalFunc[[]gameRoundResult](nil, nil),
		recognizer: recognizer,
		recorder:   audio.WASAPI{},
	}
}

func (g *gameState) set(fn func(*gameSnapshot)) {
	snapshot := g.view.Peek()
	fn(&snapshot)
	snapshot.Rev++
	g.view.Set(snapshot)
}

func (a *app) openGame() {
	a.game.set(func(s *gameSnapshot) {
		if err := a.game.recorder.Available(); err != nil {
			s.MicError = err.Error()
		} else {
			s.MicError = ""
		}
	})
}

func (a *app) gamePage() {
	ui.ScrollView().Style(s.Grow(1), s.PaddingX(pageGutter), s.PaddingBottom(a.clearanceFor())).Children(func() {
		ui.Column().Style(s.MaxWidth(780), s.Gap(16)).Children(func() {
			region(a, "the game", func() gameKey {
				snapshot := a.game.view.Get()
				return gameKey{snapshot.Phase, snapshot.Rev, a.game.length.Get(), len(a.game.history.Get())}
			}, func(k gameKey) {
				snapshot := a.game.view.Peek()
				switch snapshot.Phase {
				case gameSetup:
					a.gameSetupView(snapshot)
				case gameResult:
					a.gameResultView(snapshot)
				case gameSummary:
					a.gameSummaryView(snapshot)
				default:
					a.gameRoundView(snapshot)
				}
			})
		})
	})
}

func (a *app) gameSetupView(snapshot gameSnapshot) {
	sc := m3.Live()
	a.settingsCard("Sing the lyrics", m3.IconGame, func() {
		m3.Text(m3.BodyMedium, "Read the lyric excerpt, sing it into your microphone, and see if Meiro recognises the song. Songs keep the order of your Mix or radio queue.").Style(s.TextColor(sc.OnSurfaceVariant))
		settingRow("Session length", "Choose how many songs to play.", func() {
			m3.ButtonGroup("game-length", a.game.length, []string{"10 songs", "20 songs", "Endless"}, nil)
		})
		m3.Button(m3.ButtonSpec{Label: "Start game", Kind: m3.Filled, Size: m3.Medium56, Key: "game-start", OnClick: a.on(a.startGame)})
		status := snapshot.Provider
		if snapshot.MicError != "" {
			status += " · Microphone: " + snapshot.MicError
		}
		if snapshot.Message != "" {
			status = snapshot.Message
		}
		m3.Text(m3.BodySmall, status).Style(s.TextColor(sc.OnSurfaceVariant))
	})
}

func (a *app) gameRoundView(snapshot gameSnapshot) {
	sc := m3.Live()
	a.settingsCard("Sing this", m3.IconLyrics, func() {
		progress := "Song " + strconv.Itoa(snapshot.Round)
		if snapshot.Total > 0 {
			progress += " of " + strconv.Itoa(snapshot.Total)
		}
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			m3.EmphasizedText(m3.LabelLarge, progress)
			m3.Chip("Attempts: "+strconv.Itoa(snapshot.Attempts), true, "game-attempts")
		})
		m3.EmphasizedText(m3.HeadlineSmall, snapshot.Excerpt).Style(s.TextColor(sc.OnSurface))
		if snapshot.Phase == gameRecognizing {
			m3.LoadingIndicator(24, false)
		}
		if snapshot.Message != "" {
			m3.Text(m3.BodyMedium, snapshot.Message).Style(s.TextColor(sc.Error))
		}
		label := "Record for 10 seconds"
		if snapshot.Phase == gameRecording {
			label = "Recording…"
		}
		m3.Button(m3.ButtonSpec{Label: label, Kind: m3.Filled, Size: m3.Medium56, Disabled: snapshot.Phase != gameReady, Key: "game-record", OnClick: a.on(a.startGameRecording)})
		m3.Button(m3.ButtonSpec{Label: "End session", Kind: m3.TextOnly, Key: "game-end", OnClick: a.on(a.endGame)})
	})
}

func (a *app) gameResultView(snapshot gameSnapshot) {
	sc := m3.Live()
	headline := "Correct!"
	if snapshot.Result.Verdict != recognition.Correct {
		headline = "Not quite"
	}
	a.settingsCard(headline, m3.IconMusicNote, func() {
		title := strings.TrimSpace(snapshot.Result.Title + " – " + snapshot.Result.Artist)
		if title == "" {
			title = "Unknown song"
		}
		m3.EmphasizedText(m3.HeadlineSmall, title)
		points := "+" + strconv.Itoa(snapshot.Result.Points)
		if snapshot.Result.Points < 0 {
			points = strconv.Itoa(snapshot.Result.Points)
		}
		m3.Text(m3.BodyLarge, points+" points").Style(s.TextColor(sc.Primary))
		next := "Next song"
		if !a.game.session.HasNext() {
			next = "See results"
		}
		m3.Button(m3.ButtonSpec{Label: next, Kind: m3.Filled, Size: m3.Medium56, Key: "game-next", OnClick: a.on(a.nextRound)})
	})
}

func (a *app) gameSummaryView(snapshot gameSnapshot) {
	sc := m3.Live()
	a.settingsCard("Session complete", m3.IconGame, func() {
		accuracy := 0
		if snapshot.Correct+snapshot.Failed > 0 {
			accuracy = snapshot.Correct * 100 / (snapshot.Correct + snapshot.Failed)
		}
		ui.Row().Style(s.Gap(16)).Children(func() {
			for _, tile := range []struct{ value, label string }{
				{strconv.Itoa(snapshot.Score), "points"},
				{strconv.Itoa(snapshot.Correct), "correct"},
				{strconv.Itoa(snapshot.Failed), "missed"},
				{strconv.Itoa(accuracy) + "%", "accuracy"},
			} {
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(16), s.Gap(4), s.Radius(m3.ExtraLarge), s.Background(sc.SurfaceContainerLow)).Children(func() {
					m3.EmphasizedText(m3.TitleLarge, tile.value)
					m3.Text(m3.BodySmall, tile.label).Style(s.TextColor(sc.OnSurfaceVariant))
				})
			}
		})
		if snapshot.Skipped > 0 {
			m3.Text(m3.BodyMedium, strconv.Itoa(snapshot.Skipped)+" songs had no usable lyrics and were skipped.").Style(s.TextColor(sc.OnSurfaceVariant))
		}
		for i, result := range a.game.history.Peek() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				m3.Text(m3.BodyMedium, strconv.Itoa(i+1)+". "+strings.TrimSpace(result.Title+" – "+result.Artist)).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				m3.Text(m3.LabelMedium, result.Verdict.String())
			})
		}
		ui.Row().Style(s.Gap(12)).Children(func() {
			m3.Button(m3.ButtonSpec{Label: "Play again", Kind: m3.Filled, Size: m3.Medium56, Key: "game-again", OnClick: a.on(a.startGame)})
			m3.Button(m3.ButtonSpec{Label: "Back to setup", Kind: m3.TextOnly, Key: "game-setup", OnClick: a.on(a.endGameToSetup)})
		})
	})
}

func (a *app) startGame() {
	g := &a.game
	count := 10
	switch g.length.Peek() {
	case 1:
		count = 20
	case 2:
		count = 0
	}
	items := a.queue.items()
	start := a.queue.index()
	if start < 0 || start >= len(items) {
		start = 0
	}
	entries := make([]gamesession.Entry, 0, len(items)-start)
	for _, item := range items[start:] {
		if item.IsEpisode() {
			continue
		}
		entries = append(entries, gamesession.Entry{
			VideoID:  item.VideoID,
			Title:    item.Title,
			Artist:   item.Artist,
			Album:    item.Album,
			Duration: item.Duration,
		})
	}
	if len(entries) == 0 {
		g.set(func(s *gameSnapshot) { s.Message = "Start a Mix or add songs to your queue first." })
		return
	}
	g.session = gamesession.New(entries, count)
	g.round = round.New(3)
	g.set(func(s *gameSnapshot) {
		s.Length, s.Phase, s.Message = count, gamePreparing, "Finding lyrics…"
		s.Excerpt, s.Target, s.Result = "", gamesession.Entry{}, gameRoundResult{}
		s.Score, s.Correct, s.Failed, s.Skipped = 0, 0, 0, 0
	})
	g.history.Set(nil)
	a.pause()
	a.prepareRound()
}

type preparedRound struct {
	entry   gamesession.Entry
	excerpt gamelyrics.Excerpt
	skipped int
}

func (a *app) prepareRound() {
	g := &a.game
	if g.session == nil {
		return
	}
	client := a.client()
	g.set(func(s *gameSnapshot) { s.Phase, s.Message = gamePreparing, "Finding lyrics…" })
	startTask(a, &g.prepTask, 30*time.Second, func(ctx context.Context) (preparedRound, error) {
		skipped := 0
		for {
			entry, ok := g.session.Next()
			if !ok {
				return preparedRound{skipped: skipped}, nil
			}
			item := youtube.MusicItem{
				VideoID:  entry.VideoID,
				Title:    entry.Title,
				Artist:   entry.Artist,
				Album:    entry.Album,
				Duration: entry.Duration,
			}
			found, err := findLyrics(ctx, a.lyricsSource, client, item, parseDuration(entry.Duration))
			if ctx.Err() != nil {
				return preparedRound{}, ctx.Err()
			}
			_ = err
			var excerpt gamelyrics.Excerpt
			usable := false
			if len(found.synced) > 0 {
				excerpt, usable = gamelyrics.Select(found.synced, 30*time.Second)
			}
			if !usable && found.text != "" {
				excerpt, usable = gamelyrics.SelectPlain(found.text, 8)
			}
			if usable {
				return preparedRound{entry: entry, excerpt: excerpt, skipped: skipped}, nil
			}
			skipped++
		}
	}, func(prepared preparedRound, err error) {
		if err != nil {
			g.set(func(s *gameSnapshot) { s.Phase, s.Message = gameSetup, "Couldn't load lyrics. Try again." })
			return
		}
		if prepared.entry.VideoID == "" && prepared.entry.Title == "" {
			a.finishGame()
			return
		}
		g.round.Reset()
		g.set(func(s *gameSnapshot) {
			s.Skipped += prepared.skipped
			s.Target = prepared.entry
			s.Excerpt = prepared.excerpt.Text
			s.Attempts = g.round.Remaining()
			s.Round, s.Total = g.session.Position()
			s.Message, s.Phase = "", gameReady
		})
	})
}

func (a *app) startGameRecording() {
	g := &a.game
	g.set(func(s *gameSnapshot) { s.Phase, s.Message = gameRecording, "Recording… keep singing." })
	startTask(a, &g.recordTask, 20*time.Second, func(ctx context.Context) ([]byte, error) {
		return g.recorder.Record(ctx, 10*time.Second)
	}, func(wav []byte, err error) {
		if err != nil {
			g.set(func(s *gameSnapshot) {
				s.Phase, s.Message, s.Attempts = gameReady, "Recording failed: "+err.Error(), g.round.Remaining()
			})
			return
		}
		a.recognize(wav)
	})
}

func (a *app) recognize(wav []byte) {
	g := &a.game
	entry := g.view.Peek().Target
	target := recognition.Target{Title: entry.Title, Artist: entry.Artist, VideoID: entry.VideoID}
	recognizer := g.recognizer
	if _, ok := recognizer.(demoRecognizer); ok {
		recognizer = demoRecognizer{target: func() gamesession.Entry { return entry }}
	}
	g.set(func(s *gameSnapshot) { s.Phase, s.Message = gameRecognizing, "Checking the melody…" })
	startTask(a, &g.recognizeTask, 25*time.Second, func(ctx context.Context) ([]recognition.Candidate, error) {
		return recognizer.Recognize(ctx, wav)
	}, func(candidates []recognition.Candidate, err error) {
		if err != nil {
			g.set(func(s *gameSnapshot) {
				s.Phase, s.Message, s.Attempts = gameReady, "Recognition is unavailable. Try again.", g.round.Remaining()
			})
			return
		}
		a.applyMatch(recognition.Validate(candidates, target))
	})
}

func (a *app) applyMatch(match recognition.Match) {
	g := &a.game
	if match.Verdict == recognition.Correct {
		attempt := g.round.Use()
		if attempt == 0 {
			attempt = 1
		}
		points := scoring.Default().Points(attempt)
		result := gameRoundResult{
			Title:   g.view.Peek().Target.Title,
			Artist:  g.view.Peek().Target.Artist,
			VideoID: g.view.Peek().Target.VideoID,
			Verdict: match.Verdict,
			Points:  points,
		}
		g.set(func(s *gameSnapshot) {
			s.Score += points
			s.Correct++
			s.Result = result
			g.history.Set(append(g.history.Peek(), result))
			s.Message, s.Phase = "", gameResult
		})
		return
	}
	if match.Verdict == recognition.Ambiguous {
		g.set(func(s *gameSnapshot) {
			s.Message, s.Attempts, s.Phase = "Not sure. Try again.", g.round.Remaining(), gameReady
		})
		return
	}
	g.round.Use()
	if g.round.Remaining() > 0 {
		message := "That's not it. Try again."
		if match.Verdict == recognition.NoMatch {
			message = "No match. Try again."
		}
		g.set(func(s *gameSnapshot) {
			s.Message, s.Attempts, s.Phase = message, g.round.Remaining(), gameReady
		})
		return
	}
	result := gameRoundResult{
		Title:   g.view.Peek().Target.Title,
		Artist:  g.view.Peek().Target.Artist,
		VideoID: g.view.Peek().Target.VideoID,
		Verdict: match.Verdict,
		Points:  scoring.Default().Miss,
	}
	g.set(func(s *gameSnapshot) {
		s.Score += result.Points
		s.Failed++
		s.Result = result
		g.history.Set(append(g.history.Peek(), result))
		s.Message, s.Phase = "", gameResult
	})
}

func (a *app) nextRound() {
	if !a.game.session.HasNext() {
		a.finishGame()
		return
	}
	a.prepareRound()
}

func (a *app) finishGame() {
	a.game.set(func(s *gameSnapshot) { s.Phase, s.Message = gameSummary, "" })
}

func (a *app) endGame() {
	g := &a.game
	g.prepTask.stop()
	g.recordTask.stop()
	g.recognizeTask.stop()
	a.finishGame()
}

func (a *app) endGameToSetup() {
	a.endGame()
	a.game.set(func(s *gameSnapshot) { s.Phase = gameSetup })
}
