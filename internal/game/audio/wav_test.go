package audio

import (
	"encoding/binary"
	"testing"
)

func TestWAV(t *testing.T) {
	wav := WAV([]byte{1, 2, 3, 4}, 16000, 1, 16)
	if string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" || string(wav[36:40]) != "data" {
		t.Fatalf("bad WAV header: %q", wav[:44])
	}
	if got := binary.LittleEndian.Uint32(wav[40:44]); got != 4 {
		t.Fatalf("data size = %d, want 4", got)
	}
	if got := binary.LittleEndian.Uint32(wav[24:28]); got != 16000 {
		t.Fatalf("sample rate = %d, want 16000", got)
	}
}
