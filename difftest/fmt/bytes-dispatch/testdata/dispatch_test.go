package fmt_test

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func publicBytesDispatch(data []byte, width, prec, flags int, verb rune) string {
	format := []byte{':', '%'}
	for _, flag := range []struct {
		mask int
		text byte
	}{{4, '-'}, {8, '0'}, {16, '#'}, {32, '+'}, {64, ' '}} {
		if flags&flag.mask != 0 {
			format = append(format, flag.text)
		}
	}
	if flags&1 != 0 {
		format = append(format, '*')
	}
	if flags&2 != 0 {
		format = strconv.AppendInt(append(format, '.'), int64(prec), 10)
	}
	format = append(format, string(verb)...)
	if flags&1 != 0 {
		return fmt.Sprintf(string(format), width, data)
	}
	return fmt.Sprintf(string(format), data)
}

func TestGoLeanFmtBytesDispatch(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_BYTES_DISPATCH_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, output, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing Lean output", i)
		}
		fields := strings.SplitN(input, " ", 5)
		var width, prec, flags int
		var verb rune
		if _, err := fmt.Sscan(input, &width, &prec, &flags, &verb); err != nil {
			t.Fatal(err)
		}
		data, err := hex.DecodeString(fields[4])
		if err != nil {
			t.Fatal(err)
		}
		if flags&128 != 0 {
			data = nil
		} else if data == nil {
			data = []byte{}
		}
		want := publicBytesDispatch(data, width, prec, flags, verb)
		got := fmt.GoLeanFmtBytesDispatch(data, width, prec, flags, verb)
		if got != want || output != hex.EncodeToString([]byte(want)) {
			t.Fatalf("case %d (%s): Go %q, Lean %s, expected %q", i, input, got, output, want)
		}
		if verb == 'v' && flags&16 != 0 && len(data) == 0 {
			empty := ":[]byte{}"
			if data == nil {
				empty = ":[]byte(nil)"
			}
			if got != empty {
				t.Fatalf("case %d (%s): empty slice output %q, want %q", i, input, got, empty)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
