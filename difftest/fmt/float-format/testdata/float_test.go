package fmt_test

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

func publicFloatFormat(arg any, verb rune, width, prec, flags int) string {
	format := []byte{':', '%'}
	for _, flag := range []struct {
		mask int
		text byte
	}{{4, '-'}, {8, '0'}, {16, '+'}, {32, ' '}, {64, '#'}} {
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
	format = append(format, byte(verb))
	if flags&1 != 0 {
		return fmt.Sprintf(string(format), width, arg)
	}
	return fmt.Sprintf(string(format), arg)
}

func TestGoLeanFmtFloatFormat(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_FLOAT_FORMAT_CASES"))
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
		var word, imaginary uint64
		var verb rune
		var size, width, prec, flags int
		if _, err := fmt.Sscan(input, &word, &imaginary, &size, &verb, &width, &prec, &flags); err != nil {
			t.Fatal(err)
		}
		f, g := math.Float64frombits(word), math.Float64frombits(imaginary)
		var arg any = f
		var z any = complex(f, g)
		if size == 32 {
			arg, z = float32(f), complex64(complex(f, g))
		}
		normalized := verb
		switch verb {
		case 'v', 'z':
			normalized = 'g'
		case 'F':
			normalized = 'f'
		}
		low, zero := fmt.GoLeanFmtFloatFormat(word, size, normalized, width, prec, flags)
		scalar, pair, plus := fmt.GoLeanFmtFloatDispatch(word, imaginary, size, verb, width, prec, flags)
		want := fmt.Sprintf("%x|%x|%x|%t",
			publicFloatFormat(arg, normalized, width, prec, flags),
			publicFloatFormat(arg, verb, width, prec, flags),
			publicFloatFormat(z, verb, width, prec, flags), flags&16 != 0 && verb != 'v')
		got := fmt.Sprintf("%x|%x|%x|%t", low, scalar, pair, plus)
		if got != want || output != want || zero != (flags&8 != 0) {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s, zero %t", i, input, got, output, want, zero)
		}
		if normalized == 'g' && word == 0x7ff0000000000000 && size == 64 {
			toggled, _ := fmt.GoLeanFmtFloatFormat(word, size, normalized, width, prec, flags^8)
			if toggled != low {
				t.Fatalf("case %d: zero flag changed positive infinity formatting", i)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
