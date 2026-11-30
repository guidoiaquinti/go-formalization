package rand

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func describeFramingView(b []byte) string {
	if b == nil {
		return "nil"
	}
	var parts []string
	for _, b := range b {
		parts = append(parts, strconv.Itoa(int(b)))
	}
	return fmt.Sprintf("%d:%s", cap(b), strings.Join(parts, ","))
}

func observeFraming(b []byte) (text string) {
	defer func() {
		if p := recover(); p != nil {
			r, ok := p.(runtime.Error)
			if !ok || !strings.Contains(r.Error(), "slice bounds out of range") {
				panic(p)
			}
			text = "panic"
		}
	}()
	buf, rest, ok := readUint8LengthPrefixed(b)
	if !ok {
		if buf != nil || rest != nil {
			return "invalid rejection"
		}
		return "false:nil:nil"
	}
	for _, view := range []struct {
		bytes  []byte
		offset int
	}{{buf, 1}, {rest, 1 + len(buf)}} {
		if cap(view.bytes) != 0 && &view.bytes[:cap(view.bytes)][0] != &b[:cap(b)][view.offset] {
			return "invalid alias"
		}
	}
	return fmt.Sprintf("true/%s/%s", describeFramingView(buf), describeFramingView(rest))
}

func TestGoLeanChaChaFraming(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CHACHA_FRAMING"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decode := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c struct {
			Present       bool
			Cells, Prefix []byte
			Length        int
			Want          string
		}
		if err := decode.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no framing cases")
			}
			t.Logf("both pinned framing helpers agree in %d cases", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var input []byte
		if c.Present {
			cells := make([]byte, len(c.Cells))
			copy(cells, c.Cells)
			input = cells[:c.Length]
		}
		rest, found := cutPrefix(input, c.Prefix)
		start := 0
		if found {
			start = len(c.Prefix)
		}
		if cap(rest) != 0 && &rest[:cap(rest)][0] != &input[:cap(input)][start] {
			t.Fatalf("row %d: cutPrefix returned separate backing", i)
		}
		got := fmt.Sprintf("%t/%s|%s", found, describeFramingView(rest), observeFraming(input))
		if got != c.Want {
			t.Fatalf("row %d: got %s, Lean %s", i, got, c.Want)
		}
	}
}
