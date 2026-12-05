package errors_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanErrorStringError(t *testing.T) {
	var rows strings.Builder
	returned := false
	func() {
		defer func() { recover() }()
		errors.GoLeanErrorStringError("", true)
		returned = true
	}()
	if returned {
		t.Fatal("nil errorString receiver returned")
	}
	rows.WriteString("0|panic\n")

	add := func(text string) {
		got := errors.GoLeanErrorStringError(text, false)
		if got != text {
			t.Fatalf("Error on %q returned %q", text, got)
		}
		rows.WriteByte('1')
		for i := range len(text) {
			fmt.Fprintf(&rows, " %d", text[i])
		}
		rows.WriteString("|ok")
		for i := range len(got) {
			fmt.Fprintf(&rows, " %d", got[i])
		}
		rows.WriteByte('\n')
	}
	for _, text := range []string{"", "\x00", "\n\r\t", "sample", "é🧪", "\xff\xc0\x80", strings.Repeat("x\x00é", 1024)} {
		add(text)
	}
	for b := range 256 {
		add(string([]byte{byte(b)}))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			raw := make([]byte, random.IntN(129))
			for i := range raw {
				raw[i] = byte(random.Uint32())
			}
			add(string(raw))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ERROR_STRING_ERROR_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
