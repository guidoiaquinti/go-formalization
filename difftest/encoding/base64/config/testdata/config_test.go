package base64

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func goLeanWithPadding(enc *Encoding, pad rune) (next *Encoding, panicValue any) {
	defer func() { panicValue = recover() }()
	return enc.WithPadding(pad), nil
}

func TestGoLeanBase64Config(t *testing.T) {
	var alphabet [64]byte
	for i := range alphabet {
		alphabet[i] = byte(192 + i)
	}
	sources := []*Encoding{StdEncoding, NewEncoding(string(alphabet[:])).WithPadding(NoPadding).Strict(), new(Encoding)}
	var rows strings.Builder
	observe := func(id int, pad rune) {
		original := sources[id]
		before := *original
		strict := original.Strict()
		wantStrict := before
		wantStrict.strict = true
		if strict == original || *strict != wantStrict || *original != before {
			t.Fatalf("configuration %d: Strict did not produce an independent strict copy", id)
		}
		fmt.Fprintf(&rows, "%d %d|%d %t", id, pad, strict.padChar, strict.strict)
		var message string
		code := 0
		switch {
		case pad != NoPadding && (pad < 0 || pad > 255 || pad == '\r' || pad == '\n'):
			code, message = 1, "invalid padding"
		case pad != NoPadding && (id == 2 || strings.IndexByte(string(before.encode[:]), byte(pad)) >= 0):
			code, message = 2, "padding contained in alphabet"
		}
		got, panicValue := goLeanWithPadding(original, pad)
		if *original != before || (panicValue != nil) != (code != 0) ||
			(panicValue != nil && panicValue != message) {
			t.Fatalf("configuration %d padding %d: panic=%v want %q, or receiver changed", id, pad, panicValue, message)
		}
		if code == 0 {
			want := before
			want.padChar = pad
			if got == original || *got != want {
				t.Fatalf("configuration %d padding %d: incorrect copy", id, pad)
			}
			fmt.Fprintf(&rows, " 0 %d %t\n", got.padChar, got.strict)
		} else {
			fmt.Fprintf(&rows, " %d\n", code)
		}
	}
	for id := range sources {
		for pad := rune(-2); pad <= 263; pad++ {
			observe(id, pad)
		}
		observe(id, math.MinInt32)
		observe(id, math.MaxInt32)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			pad := rune(random.Uint32())
			if j%2 == 0 {
				pad %= 256
			}
			observe(random.IntN(len(sources)), pad)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE64_CONFIG_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
