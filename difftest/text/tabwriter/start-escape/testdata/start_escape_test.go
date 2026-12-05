package tabwriter

import "testing"

func TestGoLeanStartEscape(t *testing.T) {
	closers := map[byte]byte{255: 255, '<': '>', '&': ';'}
	for previous := range 256 {
		for opener := range 256 {
			writer := Writer{endChar: byte(previous)}
			writer.startEscape(byte(opener))
			want, known := closers[byte(opener)]
			if !known {
				want = byte(previous)
			}
			if writer.endChar != want {
				t.Fatalf("previous %d opener %d: got %d, want %d", previous, opener, writer.endChar, want)
			}
		}
	}
}
