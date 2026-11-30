package jsonopts

import (
	"bufio"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanWhitespaceOptions(t *testing.T) {
	testGoLeanWhitespaceOptions(t, 62916)
}

func testGoLeanWhitespaceOptions(t *testing.T, expectedRows int) {
	t.Helper()
	type options struct {
		Flags          [3]int
		IndentPresent  bool
		Indent, Prefix string
	}
	fields := [3]jsonflags.Bools{jsonflags.Multiline, jsonflags.SpaceAfterColon, jsonflags.SpaceAfterComma}
	native := func(r options) Struct {
		s := Struct{Indent: r.Indent, IndentPrefix: r.Prefix}
		for i, v := range r.Flags {
			if v == 1 {
				s.Flags.Set(fields[i])
			}
			if v == 2 {
				s.Flags.Set(fields[i] | 1)
			}
		}
		if r.IndentPresent {
			s.Flags.Set(jsonflags.Indent | 1)
		}
		s.Flags.Set(jsonflags.EscapeForHTML | 1)
		return s
	}
	readFlag := func(s Struct, f jsonflags.Bools) int {
		if !s.Flags.Has(f) {
			return 0
		}
		if !s.Flags.Get(f) {
			return 1
		}
		return 2
	}
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	octets := func(s string) string {
		out := make([]string, len(s))
		for i, b := range []byte(s) {
			out[i] = strconv.Itoa(int(b))
		}
		return strings.Join(out, ",")
	}
	f, err := os.Open(os.Getenv("GOLEAN_JSONOPTS_WHITESPACE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	input := gob.NewDecoder(bufio.NewReader(f))
	for n := 0; ; n++ {
		var r struct {
			A, B options
			Want string
		}
		if err := input.Decode(&r); err == io.EOF && n == expectedRows {
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", n, err)
		}
		a, b := native(r.A), native(r.B)
		changed := ChangedWhitespace(a, b)
		a.InitializeMultiline()
		if !a.Flags.Has(jsonflags.EscapeForHTML) || !a.Flags.Get(jsonflags.EscapeForHTML) {
			t.Fatalf("row %d: initialization changed unrelated flag", n)
		}
		got := fmt.Sprintf("%d|%d|%d|%d|%s|%s|%d", readFlag(a, fields[0]), readFlag(a, fields[1]), readFlag(a, fields[2]),
			bit(a.Flags.Has(jsonflags.Indent)), octets(a.Indent), octets(a.IndentPrefix), bit(changed))
		if got != r.Want {
			t.Fatalf("row %d: Go %q, Lean %q", n, got, r.Want)
		}
	}
}
