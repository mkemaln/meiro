package session

import "strings"

type Entry struct {
	VideoID  string
	Title    string
	Artist   string
	Album    string
	Duration string
}

type Session struct {
	entries []Entry
	index   int
	limit   int
	seen    map[string]struct{}
}

func New(entries []Entry, limit int) *Session {
	s := &Session{limit: limit, seen: make(map[string]struct{})}
	s.Extend(entries)
	return s
}

func (s *Session) Extend(entries []Entry) {
	for _, entry := range entries {
		if entry.VideoID == "" && entry.Title == "" {
			continue
		}
		key := entry.VideoID
		if key == "" {
			key = strings.ToLower(entry.Title + "|" + entry.Artist)
		}
		if _, ok := s.seen[key]; ok {
			continue
		}
		s.seen[key] = struct{}{}
		s.entries = append(s.entries, entry)
	}
}

func (s *Session) Next() (Entry, bool) {
	if !s.HasNext() {
		return Entry{}, false
	}
	entry := s.entries[s.index]
	s.index++
	return entry, true
}

func (s *Session) HasNext() bool {
	return s.index < len(s.entries) && (s.limit <= 0 || s.index < s.limit)
}

func (s *Session) Position() (int, int) {
	return s.index, s.Total()
}

func (s *Session) Total() int {
	if s.limit <= 0 {
		return 0
	}
	return min(s.limit, len(s.entries))
}

func (s *Session) Count() int { return s.index }
