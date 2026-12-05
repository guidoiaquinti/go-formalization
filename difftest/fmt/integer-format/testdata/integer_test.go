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

func publicInteger(value uint64, width, prec, verb, flags int) string {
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
	format = append(format, "boOdxX"[verb])
	var arg any = value
	if flags&16 != 0 {
		arg = int64(value)
	}
	if flags&1 != 0 {
		return fmt.Sprintf(string(format), width, arg)
	}
	return fmt.Sprintf(string(format), arg)
}

func TestGoLeanFmtIntegerFormat(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_INTEGER_FORMAT_CASES"))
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
		var width, prec, verb, flags int
		if _, err := fmt.Sscan(input, &value, &width, &prec, &verb, &flags); err != nil {
			t.Fatal(err)
		}
		want := publicInteger(value, width, prec, verb, flags)
		// Check the zero-precision theorem independently of public Sprintf.
		if value == 0 && prec == 0 && flags&2 != 0 {
			spaces := 0
			if flags&1 != 0 {
				spaces = width
			}
			if empty := ":" + strings.Repeat(" ", spaces); want != empty {
				t.Fatalf("case %d (%s): public output %q, want %q", i, input, want, empty)
			}
		}
		got, zero := fmt.GoLeanFmtInteger(value, width, prec, verb, flags)
		wantZero := flags&8 != 0
		lean := strings.Split(output, "|")
		if len(lean) != 8 {
			t.Fatalf("case %d: unexpected Lean snapshot %q", i, output)
		}
		if got != want || zero != wantZero ||
			lean[0] != hex.EncodeToString([]byte(want)) || lean[1] != strconv.FormatBool(wantZero) {
			t.Fatalf("case %d (%s): Go %x|%t, Lean %s, expected %x|%t", i, input, got, zero, output, want, wantZero)
		}
		for index, leading := range []bool{false, true} {
			const signed, sharp = 16, 128
			publicFlags := flags &^ (signed | sharp)
			if leading {
				publicFlags |= sharp
			}
			want := publicInteger(value, width, prec, 4, publicFlags)
			got, savedSharp, savedZero := fmt.GoLeanFmt0x64(value, width, prec, flags, leading)
			wantSharp := flags&sharp != 0
			offset := 2 + 3*index
			if got != want || savedSharp != wantSharp || savedZero != wantZero ||
				lean[offset] != hex.EncodeToString([]byte(want)) ||
				lean[offset+1] != strconv.FormatBool(wantSharp) ||
				lean[offset+2] != strconv.FormatBool(wantZero) {
				t.Fatalf("case %d (%s), prefix %t: Go %q|%t|%t, Lean %v, expected %q|%t|%t",
					i, input, leading, got, savedSharp, savedZero, lean[offset:offset+3], want, wantSharp, wantZero)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
