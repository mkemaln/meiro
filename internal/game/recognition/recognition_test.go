package recognition

import "testing"

func TestValidate(t *testing.T) {
	target := Target{Title: "Yellow", Artist: "Coldplay", VideoID: "vid-1"}
	cases := []struct {
		name       string
		candidates []Candidate
		want       Verdict
	}{
		{"empty", nil, NoMatch},
		{"match by video id", []Candidate{{Title: "Yellow (Live)", Artist: "Coldplay", VideoID: "vid-1", Score: 0.9}}, Correct},
		{"match by name", []Candidate{{Title: "Yellow!", Artist: "Coldplay", Score: 0.8}}, Correct},
		{"other song", []Candidate{{Title: "Viva La Vida", Artist: "Coldplay", VideoID: "vid-2", Score: 0.9}}, Incorrect},
		{"low confidence", []Candidate{{Title: "Yellow", Artist: "Coldplay", Score: 0.4}}, Ambiguous},
		{"best candidate wins", []Candidate{
			{Title: "Viva La Vida", Artist: "Coldplay", Score: 0.7},
			{Title: "Yellow", Artist: "Coldplay", Score: 0.95},
		}, Correct},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Validate(tc.candidates, target).Verdict; got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	for _, pair := range [][2]string{
		{"Yellow (Official Video)", "yellow"},
		{"Bohemian Rhapsody - Remastered", "bohemian rhapsody"},
		{"A,B.C!", "a b c"},
	} {
		if got := Normalize(pair[0]); got != pair[1] {
			t.Errorf("Normalize(%q) = %q, want %q", pair[0], got, pair[1])
		}
	}
}
