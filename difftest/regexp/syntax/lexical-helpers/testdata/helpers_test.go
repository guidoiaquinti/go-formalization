package syntax

import (
	"bufio"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

const alnums = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func lexicalWire(s string) string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}

func prefixOracle(s string) (int, string, bool) {
	end := strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' })
	if end < 0 {
		end = len(s)
	}
	if end == 0 || end > 1 && s[0] == '0' {
		return 0, "", false
	}
	if end > 9 {
		return -1, s[end:], true
	}
	v, _ := strconv.Atoi(s[:end])
	return v, s[end:], true
}

func repeatOracle(s string) (low, high int, rest string, ok bool) {
	if !strings.HasPrefix(s, "{") {
		return
	}
	var prefixOK bool
	low, s, prefixOK = prefixOracle(s[1:])
	if !prefixOK || s == "" {
		return
	}
	switch s[0] {
	case ',':
		s = s[1:]
		if s == "" {
			return
		}
		if strings.HasPrefix(s, "}") {
			high = -1
		} else {
			high, s, prefixOK = prefixOracle(s)
			if !prefixOK {
				return
			}
			if high < 0 {
				low = -1
			}
		}
	default:
		high = low
	}
	rest, ok = strings.CutPrefix(s, "}")
	if !ok {
		rest = ""
	}
	return
}

func TestGoLeanLexicalHelpers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REGEXP_LEXICAL_HELPERS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	in := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c struct {
			Rune      rune
			Raw, Want string
		}
		if err := in.Decode(&c); err != nil {
			if errors.Is(err, io.EOF) && row > 0 {
				t.Logf("%d pinned lexical observations", row)
				return
			}
			t.Fatal(err)
		}
		validate := func(failure error) string {
			if failure == nil {
				return "ok"
			}
			e, ok := failure.(*Error)
			if !ok || e.Code != ErrInvalidUTF8 {
				t.Fatalf("row %d unexpected UTF8 error %v", row, failure)
			}
			return "error:" + lexicalWire(e.Expr)
		}
		var p parser
		code, rest, failure := nextRune(c.Raw)
		next := validate(failure)
		if failure == nil {
			next = fmt.Sprintf("%d:%s", code, lexicalWire(rest))
		}
		if failure != nil && (code != 0 || rest != "") {
			t.Fatal("nextRune error returned nonzero fields")
		}
		n, nrest, nOK := p.parseInt(c.Raw)
		lo, hi, rrest, rOK := p.parseRepeat(c.Raw)
		got := fmt.Sprintf("%t|%d|%t|%s|%s|%d:%s:%t|%d:%d:%s:%t", isalnum(c.Rune), unhex(c.Rune),
			isValidCaptureName(c.Raw), validate(checkUTF8(c.Raw)), next, n, lexicalWire(nrest), nOK, lo, hi, lexicalWire(rrest), rOK)

		hex := -1
		if c.Rune >= 0 && c.Rune < 128 {
			hex = strings.IndexByte("0123456789abcdef", byte(c.Rune))
			if hex < 0 {
				hex = strings.IndexByte("0123456789ABCDEF", byte(c.Rune))
			}
		}
		full := "ok"
		for index, r := range c.Raw {
			if r == utf8.RuneError {
				decoded, width := utf8.DecodeRuneInString(c.Raw[index:])
				if decoded == utf8.RuneError && width == 1 {
					full = "error:" + lexicalWire(c.Raw[index:])
					break
				}
			}
		}
		wantRune, width := utf8.DecodeRuneInString(c.Raw)
		wantNext := fmt.Sprintf("%d:%s", wantRune, lexicalWire(c.Raw[width:]))
		if wantRune == utf8.RuneError && width == 1 {
			wantNext = "error:" + lexicalWire(c.Raw)
		}
		value, vrest, vOK := prefixOracle(c.Raw)
		low, high, tRest, tOK := repeatOracle(c.Raw)
		want := fmt.Sprintf("%t|%d|%t|%s|%s|%d:%s:%t|%d:%d:%s:%t", c.Rune >= 0 && c.Rune < 128 && strings.IndexRune(alnums, c.Rune) >= 0, hex,
			c.Raw != "" && strings.IndexFunc(c.Raw, func(r rune) bool { return r != '_' && strings.IndexRune(alnums, r) < 0 }) < 0,
			full, wantNext, value, lexicalWire(vrest), vOK, low, high, lexicalWire(tRest), tOK)
		if got != want || got != c.Want {
			t.Fatalf("row %d raw %q: Go %q Lean %q oracle %q", row, c.Raw, got, c.Want, want)
		}
	}
}
