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

func publicInteger(value uint64, width, prec int, verb rune, flags int) string {
	format := []byte{':', '%'}
	for _, flag := range []struct {
		mask int
		text byte
	}{{4, '-'}, {8, '0'}, {32, '+'}, {64, ' '}, {128, '#'}} {
		if flags&flag.mask != 0 {
			format = append(format, flag.text)
		}
	}
	if flags&1 != 0 {
		// A literal zero would be parsed as a flag, so use a star argument.
		format = append(format, '*')
	}
	if flags&2 != 0 {
		format = strconv.AppendInt(append(format, '.'), int64(prec), 10)
	}
	format = append(format, string(verb)...)
	var arg any = value
	if flags&16 != 0 {
		arg = int64(value)
	}
	if flags&1 != 0 {
		return fmt.Sprintf(string(format), width, arg)
	}
	return fmt.Sprintf(string(format), arg)
}

func TestGoLeanFmtIntegerDispatch(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_INTEGER_DISPATCH_CASES"))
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
		var value uint64
		var width, prec, flags int
		var verb rune
		if _, err := fmt.Sscan(input, &value, &width, &prec, &verb, &flags); err != nil {
			t.Fatal(err)
		}
		want := publicInteger(value, width, prec, verb, flags)
		got := fmt.GoLeanFmtIntegerDispatch(value, width, prec, verb, flags)
		if got != want || output != hex.EncodeToString([]byte(want)) {
			t.Fatalf("case %d (%s): Go %q, Lean %s, expected %q", i, input, got, output, want)
		}
		if verb == 'v' && flags&128 != 0 && flags&16 == 0 {
			// %#v clears plus, keeps space, and forces the lowercase hex branch.
			wantHex := publicInteger(value, width, prec, 'x', flags&^32)
			if got != wantHex {
				t.Fatalf("case %d (%s): unsigned sharp v %q, expected %q", i, input, got, wantHex)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
