# Singing game

A user turns a Mix or radio queue into a singing challenge: each round shows a lyric excerpt, records a short singing sample, and awards points when recognition matches the target song. Sessions are 10 songs, 20 songs or endless.

## Sub-features

- `game-setup` picks a session length, checks the microphone and starts a session from the current queue. An empty queue explains what to do instead.
- `game-round` shows the excerpt, song number and attempts left, then records for ten seconds.
- `game-recognition` validates the provider result against the target: a confident match scores, a wrong match or no match costs an attempt, and an ambiguous result or provider error costs nothing.
- `game-summary` shows score, correct, missed, accuracy and a per-song history, with an option to play again.

## How to get to it (user POV)

- Click Game in the navigation rail.
- Pick 10 songs, 20 songs or Endless, then click Start game.
- Click Record for 10 seconds and sing the excerpt.
- Click Next song after the answer, then See results at the end.

## Driving it with the headless tester

Preconditions:

- `newTestApp(t)` stubs the recorder with `gameaudio.Fake{}`, so no test opens the microphone.
- Seed the queue with `a.queue.setItems` and set the index, and make `a.lyricsSource` return synced lines.
- Replace `a.game.recognizer` with `fake.Recognizer` to choose match, wrong match or error.
- `game_test.go` covers a full session (match, then three wrong matches), a provider error that keeps all attempts, and starting with no queue.

## Gotchas

- The round number shown is the position already taken from the snapshot, so the first round reads "Song 1 of 2".
- A technical failure must not consume an attempt; only a confident wrong match does.
- Real microphone capture is Windows-only and needs a native Windows check. The orb Desktop cannot prove it.
- ACRCloud credentials come from `MEIRO_ACRCLOUD_HOST`, `MEIRO_ACRCLOUD_KEY` and `MEIRO_ACRCLOUD_SECRET`; without them the app uses demo recognition.
