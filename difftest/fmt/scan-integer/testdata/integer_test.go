package fmt_test

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type scanIntegerType interface {
	int8 | int16 | int32 | int64 | uint8 | uint16 | uint32 | uint64
}

func scanPublic[T scanIntegerType](text string, verb rune) string {
	var value T
	_, err := fmt.Sscanf(text, "%"+string(verb), &value)
	switch err {
	case nil:
		return fmt.Sprint(value)
	case io.EOF:
		return "eof"
	default:
		if num, ok := err.(*strconv.NumError); ok {
			status := 1
			if num.Err == strconv.ErrRange {
				status = 2
			}
			return fmt.Sprintf("%s,%d,%x", num.Func, status, num.Num)
		}
		return fmt.Sprintf("message,%x", err.Error())
	}
}

func specInteger(text string, verb rune, size int) string {
	switch size {
	case 8:
		return scanPublic[int8](text, verb) + "|" + scanPublic[uint8](text, verb)
	case 16:
		return scanPublic[int16](text, verb) + "|" + scanPublic[uint16](text, verb)
	case 32:
		return scanPublic[int32](text, verb) + "|" + scanPublic[uint32](text, verb)
	default:
		return scanPublic[int64](text, verb) + "|" + scanPublic[uint64](text, verb)
	}
}

func TestGoLeanFmtScanInteger(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCAN_INTEGER_CASES"))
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
		var verb rune
		var size int
		if _, err := fmt.Sscan(input, &verb, &size); err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(input)[2:]
		data := make([]byte, len(fields))
		for j, field := range fields {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(b)
		}
		text := string(data)
		want := specInteger(text, verb, size)
		got := fmt.GoLeanFmtScanInteger(text, verb, size, true) + "|" +
			fmt.GoLeanFmtScanInteger(text, verb, size, false)
		if got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
