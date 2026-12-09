package lyrics

import (
	"strings"
	"testing"
	"time"

	core "github.com/elianiva/meiro/internal/lyrics"
)

func TestSelect(t *testing.T) {
	lines := []core.Line{
		{At: 0, Text: "Na na na"},
		{At: 2 * time.Second, Text: "Singing along to the melody tonight"},
		{At: 4 * time.Second, Text: "Everybody knows the words by heart"},
		{At: 6 * time.Second, Text: "Na na na"},
	}
	excerpt, ok := Select(lines, 30*time.Second)
	if !ok {
		t.Fatal("expected an excerpt")
	}
	if !strings.Contains(excerpt.Text, "Singing along to the melody tonight") || !strings.Contains(excerpt.Text, "Everybody knows") {
		t.Fatalf("excerpt missed the singable lines: %q", excerpt.Text)
	}
}

func TestSelectSkipsInstrumentalOnly(t *testing.T) {
	lines := []core.Line{{At: 0, Text: "Na na"}, {At: time.Second, Text: "Oh oh"}}
	if _, ok := Select(lines, 30*time.Second); ok {
		t.Fatal("instrumental-only lines must not make an excerpt")
	}
}

func TestSelectPlain(t *testing.T) {
	text := "\n\nHello there, this is a line with words\nShort\nAnother singable line with words\n"
	excerpt, ok := SelectPlain(text, 8)
	if !ok {
		t.Fatal("expected a plain excerpt")
	}
	if strings.Contains(excerpt.Text, "Short") || !strings.Contains(excerpt.Text, "Hello there") {
		t.Fatalf("unexpected plain excerpt: %q", excerpt.Text)
	}
}
