package runtime_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPointerStrings(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_POINTER_STRINGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Mode, Explicit, Length int
			Present, CrossPage     bool
			Input                  []byte
			Wide                   []uint16
			Want                   string
		}
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d pinned Go pointer/string rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var got string
		if c.Mode == 0 {
			result := runtime.GoLeanPointerStrings(c.Input, c.Present, c.CrossPage, c.Explicit, c.Length)
			payload := pointerOctets(result.Bytes)
			if result.Rejected {
				payload = "negative"
			}
			got = fmt.Sprintf("%d|%s|%s|%t:%s|%s|%s", result.Length, pointerOctets(result.Terminated),
				pointerOctets(result.Syscall), result.Aliases, pointerOctets(result.View), pointerOctets(result.Sized), payload)
		} else {
			length, data := runtime.GoLeanPointerWideStrings(c.Wide, c.Present)
			got = fmt.Sprintf("%d|%s", length, pointerOctets(data))
		}
		if got != c.Want {
			t.Fatalf("row %d: Go %q, want %q", i, got, c.Want)
		}
	}
}

func pointerOctets(s string) string {
	out := make([]string, len(s))
	for i, value := range []byte(s) {
		out[i] = strconv.Itoa(int(value))
	}
	return strings.Join(out, ",")
}
