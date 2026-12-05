package fmt_test

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type scanSigned int8
type scanUnsigned uint8
type scanBoolean bool
type scanText string
type scanBytes []byte

type scanMethod struct {
	mode     int
	recorded rune
}

var errScanMethod = errors.New("scanner failure")

func (s *scanMethod) Scan(_ fmt.ScanState, verb rune) error {
	s.recorded = verb
	switch s.mode {
	case 1:
		return io.EOF
	case 2:
		return errScanMethod
	}
	return nil
}

func newDestination(kind int) any {
	switch kind {
	case 0:
		return new(int8)
	case 1:
		return new(scanSigned)
	case 2:
		return new(uint8)
	case 3:
		return new(scanUnsigned)
	case 4:
		return new(bool)
	case 5:
		return new(scanBoolean)
	case 6:
		return new(string)
	case 7:
		return new(scanText)
	case 8:
		return new([]byte)
	case 9:
		return new(scanBytes)
	case 10:
		return 1
	case 11:
		return new([]int)
	default:
		return &scanMethod{mode: kind - 12}
	}
}

func scanOneResult(destination any, err error) string {
	if err != nil {
		return fmt.Sprintf("err,%x", err.Error())
	}
	if scanner, ok := destination.(*scanMethod); ok {
		return fmt.Sprintf("ok,%x", string(scanner.recorded))
	}
	value := reflect.ValueOf(destination).Elem()
	var text string
	switch value.Kind() {
	case reflect.String:
		text = value.String()
	case reflect.Slice:
		text = string(value.Bytes())
	case reflect.Int8:
		text = strconv.FormatInt(value.Int(), 10)
	case reflect.Uint8:
		text = strconv.FormatUint(value.Uint(), 10)
	case reflect.Bool:
		text = strconv.FormatBool(value.Bool())
	}
	return fmt.Sprintf("ok,%x", text)
}

func TestGoLeanFmtScanOne(t *testing.T) {
	if err := fmt.GoLeanFmtScannerEOF(); err != io.ErrUnexpectedEOF {
		t.Fatalf("scanner EOF: Go returned %v, expected io.ErrUnexpectedEOF", err)
	}
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCAN_ONE_CASES"))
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
		var kind int
		var verb rune
		if _, err := fmt.Sscan(input, &kind, &verb); err != nil {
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
		direct := newDestination(kind)
		err := fmt.GoLeanFmtScanOne(text, verb, direct)
		got := scanOneResult(direct, err)
		if kind == 14 && err != errScanMethod {
			t.Fatalf("case %d: custom error identity changed", i)
		}
		public := newDestination(kind)
		_, err = fmt.Sscanf(text, "%"+string(verb), public)
		want := scanOneResult(public, err)
		if got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
