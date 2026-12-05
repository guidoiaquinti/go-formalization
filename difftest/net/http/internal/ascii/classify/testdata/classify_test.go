package ascii

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanASCIIClassify(t *testing.T) {
	var rows bytes.Buffer
	observe := func(s string) {
		t.Helper()
		ascii := strings.IndexFunc(s, func(r rune) bool { return r > 127 }) == -1
		printable := strings.IndexFunc(s, func(r rune) bool { return r < ' ' || r > '~' }) == -1
		if Is(s) != ascii || IsPrint(s) != printable {
			t.Fatalf("unexpected classification for %x", s)
		}
		fmt.Fprint(&rows, len(s))
		for i := 0; i < len(s); i++ {
			fmt.Fprintf(&rows, " %d", s[i])
		}
		fmt.Fprintf(&rows, "|%t %t", Is(s), IsPrint(s))
		folded := make([]byte, len(s))
		for i := 0; i < len(s); i++ {
			b := s[i]
			want := b
			if b >= 'A' && b <= 'Z' {
				want = byte(strings.ToLower(string(b))[0])
			}
			if lower(b) != want {
				t.Fatalf("lower(%d) = %d, want %d", b, lower(b), want)
			}
			folded[i] = want
			fmt.Fprintf(&rows, " %d", lower(b))
		}
		reversed := []byte(s)
		slices.Reverse(reversed)
		split := min(1, len(s))
		for _, pair := range [][2]string{{s, string(folded)}, {s, string(reversed)}, {s, "\x00" + s}, {s[:split], s[split:]}} {
			want := len(pair[0]) == len(pair[1])
			for i := 0; want && i < len(pair[0]); i++ {
				a, b := pair[0][i], pair[1][i]
				want = a == b || a >= 'A' && a <= 'Z' && a+32 == b || b >= 'A' && b <= 'Z' && b+32 == a
			}
			if got := EqualFold(pair[0], pair[1]); got != want {
				t.Fatalf("EqualFold(%x, %x) = %t, want %t", pair[0], pair[1], got, want)
			}
			fmt.Fprintf(&rows, " %t", want)
		}
		got, ok := ToLower(s)
		if ok != printable || printable && got != string(folded) || !printable && got != "" {
			t.Fatalf("ToLower(%x) = (%x, %t)", s, got, ok)
		}
		fmt.Fprintf(&rows, " %t", ok)
		for i := 0; i < len(got); i++ {
			fmt.Fprintf(&rows, " %d", got[i])
		}
		rows.WriteByte('\n')
	}
	observe("")
	for a := range 256 {
		observe(string([]byte{byte(a)}))
		for b := range 256 {
			observe(string([]byte{byte(a), byte(b)}))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_HTTP_ASCII_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
