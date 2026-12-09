package lyrics

import (
	"strings"
	"time"

	core "github.com/elianiva/meiro/internal/lyrics"
)

type Excerpt struct {
	Text  string
	Start time.Duration
	End   time.Duration
}

func Select(lines []core.Line, window time.Duration) (Excerpt, bool) {
	if len(lines) == 0 || window <= 0 {
		return Excerpt{}, false
	}
	bestAt, bestScore := time.Duration(0), 0
	found := false
	for i, line := range lines {
		end := line.At + window
		var words []string
		for j := i; j < len(lines) && lines[j].At <= end; j++ {
			words = append(words, strings.Fields(lines[j].Text)...)
		}
		if len(words) < 6 {
			continue
		}
		unique := make(map[string]struct{})
		for _, word := range words {
			unique[strings.ToLower(strings.Trim(word, ".,!?"))] = struct{}{}
		}
		if len(unique) < 4 {
			continue
		}
		score := len(unique)*10 + min(len(words), 40)
		if !found || score > bestScore {
			bestAt, bestScore, found = line.At, score, true
		}
	}
	if !found {
		return Excerpt{}, false
	}
	var chosen []string
	for _, line := range lines {
		if line.At < bestAt || line.At > bestAt+window {
			continue
		}
		if text := strings.TrimSpace(line.Text); text != "" {
			chosen = append(chosen, text)
		}
	}
	return Excerpt{Text: strings.Join(chosen, "\n"), Start: bestAt, End: bestAt + window}, true
}

func SelectPlain(text string, maxLines int) (Excerpt, bool) {
	var chosen []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || len(strings.Fields(line)) < 3 {
			continue
		}
		chosen = append(chosen, line)
		if len(chosen) == maxLines {
			break
		}
	}
	if len(chosen) == 0 {
		return Excerpt{}, false
	}
	return Excerpt{Text: strings.Join(chosen, "\n")}, true
}
