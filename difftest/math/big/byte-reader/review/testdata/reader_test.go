package big

import (
	"errors"
	"fmt"
	"io"
	"testing"
)

type reviewScanner struct {
	fmt.ScanState
	scalar                 rune
	size                   int
	readError, unreadError error
	trace                  string
}

func (s *reviewScanner) ReadRune() (rune, int, error) {
	s.trace += "R"
	return s.scalar, s.size, s.readError
}
func (s *reviewScanner) UnreadRune() error {
	s.trace += "U"
	return s.unreadError
}

func TestGoLeanReviewByteReader(t *testing.T) {
	readSentinel := errors.New("scanner error")
	unreadSentinel := errors.New("scanner error")
	cases := []struct {
		scalar       rune
		size         int
		want         byte
		read, unread error
		diagnostic   string
	}{
		{'€', 3, 172, nil, nil, "invalid rune U+20AC '€'"},
		{'€', 3, 172, readSentinel, unreadSentinel, ""},
		{'\u2028', 3, 40, nil, nil, "invalid rune U+2028"},
		{'😀', 1, 0, nil, io.EOF, ""},
	}
	for _, c := range cases {
		state := &reviewScanner{scalar: c.scalar, size: c.size, readError: c.read, unreadError: c.unread}
		r := byteReader{state}
		b, err := r.ReadByte()
		if b != c.want || state.trace != "R" {
			t.Fatalf("U+%04X byte=%d calls=%q", c.scalar, b, state.trace)
		}
		if c.diagnostic == "" {
			if err != c.read {
				t.Fatalf("ReadByte error lost original identity: %v", err)
			}
		} else if err == nil || err.Error() != c.diagnostic {
			t.Fatalf("U+%04X diagnostic %v, wanted %q", c.scalar, err, c.diagnostic)
		}
		if err := r.UnreadByte(); err != c.unread || state.trace != "RU" {
			t.Fatalf("UnreadByte error=%v calls=%q", err, state.trace)
		}
	}
}
