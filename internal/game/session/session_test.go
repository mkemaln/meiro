package session

import "testing"

func TestSessionKeepsOrderAndSkipsDuplicates(t *testing.T) {
	entries := []Entry{
		{VideoID: "a", Title: "A"},
		{VideoID: "b", Title: "B"},
		{VideoID: "a", Title: "A again"},
		{VideoID: "c", Title: "C"},
	}
	s := New(entries, 10)
	for _, want := range []string{"a", "b", "c"} {
		got, ok := s.Next()
		if !ok || got.VideoID != want {
			t.Fatalf("got %q (%v), want %q", got.VideoID, ok, want)
		}
	}
	if _, ok := s.Next(); ok {
		t.Fatal("session should be exhausted")
	}
}

func TestSessionLimitAndExtend(t *testing.T) {
	s := New([]Entry{{VideoID: "a"}, {VideoID: "b"}, {VideoID: "c"}}, 2)
	s.Extend([]Entry{{VideoID: "d"}})
	if _, total := s.Position(); total != 2 {
		t.Fatalf("total = %d, want 2", total)
	}
	if _, ok := s.Next(); !ok {
		t.Fatal("first song missing")
	}
	if _, ok := s.Next(); !ok {
		t.Fatal("second song missing")
	}
	if s.HasNext() {
		t.Fatal("fixed session must stop at its limit")
	}
	endless := New([]Entry{{VideoID: "a"}}, 0)
	if _, total := endless.Position(); total != 0 {
		t.Fatalf("endless total = %d, want 0", total)
	}
}
