package hex

import (
	"errors"
	"strings"
	"testing"
)

type dumpReviewWriter struct {
	calls  []string
	failAt int
	failed error
}

func (w *dumpReviewWriter) Write(p []byte) (int, error) {
	w.calls = append(w.calls, string(p))
	if len(w.calls) == w.failAt {
		return 0, w.failed
	}
	return len(p), nil
}

func TestGoLeanDumperWriteCloseReview(t *testing.T) {
	failure := errors.New("review delegate error")
	t.Run("ascii failure preserves count and full-line state", func(t *testing.T) {
		w := &dumpReviewWriter{failAt: 18, failed: failure}
		d := &dumper{w: w}
		n, err := d.Write([]byte("abcdefghijklmnopq"))
		if n != 16 || err != failure || d.used != 16 || d.n != 16 || d.closed {
			t.Fatalf("got count %d error %v and state used=%d n=%d closed=%t", n, err, d.used, d.n, d.closed)
		}
		if len(w.calls) != 18 || w.calls[0] != "00000000  " ||
			w.calls[8] != "68  " || w.calls[16] != "70  |" || w.calls[17] != "abcdefghijklmnop|\n" {
			t.Fatalf("unexpected delegate sequence %q", w.calls)
		}
	})
	t.Run("first digit failure does not consume input", func(t *testing.T) {
		w := &dumpReviewWriter{failAt: 2, failed: failure}
		d := &dumper{w: w}
		n, err := d.Write([]byte("AB"))
		if n != 0 || err != failure || d.used != 0 || d.n != 0 ||
			len(w.calls) != 2 || w.calls[0] != "00000000  " || w.calls[1] != "41 " {
			t.Fatalf("got n=%d err=%v used=%d total=%d trace=%q", n, err, d.used, d.n, w.calls)
		}
	})
	t.Run("padding failure closes immediately and is not retried", func(t *testing.T) {
		w := &dumpReviewWriter{failAt: 9, failed: failure}
		d := &dumper{w: w}
		if n, err := d.Write([]byte("abcdefg")); n != 7 || err != nil {
			t.Fatalf("setup write got (%d, %v)", n, err)
		}
		if err := d.Close(); err != failure || !d.closed || d.used != 7 ||
			len(w.calls) != 9 || w.calls[8] != "    " {
			t.Fatalf("got err=%v used=%d closed=%t trace=%q", err, d.used, d.closed, w.calls)
		}
		if err := d.Close(); err != nil || len(w.calls) != 9 {
			t.Fatalf("second close got err=%v trace=%q", err, w.calls)
		}
		if n, err := d.Write(nil); n != 0 || err == nil ||
			err.Error() != "encoding/hex: dumper closed" || len(w.calls) != 9 {
			t.Fatalf("closed write got (%d, %v), trace=%q", n, err, w.calls)
		}
	})
	t.Run("partial line keeps ascii and alignment", func(t *testing.T) {
		w := new(dumpReviewWriter)
		d := &dumper{w: w}
		if n, err := d.Write([]byte{0, 'A', 127}); n != 3 || err != nil {
			t.Fatalf("setup write got (%d, %v)", n, err)
		}
		if err := d.Close(); err != nil || !d.closed || d.used != 16 || d.n != 3 {
			t.Fatalf("close got err=%v used=%d total=%d closed=%t", err, d.used, d.n, d.closed)
		}
		want := "00000000  00 41 7f " + strings.Repeat(" ", 41) + "|.A.|\n"
		if got := strings.Join(w.calls, ""); got != want {
			t.Fatalf("line = %q, want %q", got, want)
		}
	})
}
