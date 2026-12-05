package fmt_test

import (
	"bufio"
	"errors"
	. "fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFmtErrorWrap(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_ERROR_WRAP_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, want, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing expected state", i)
		}
		fields := strings.Fields(input)
		n := make([]int, len(fields))
		for j, field := range fields {
			n[j], err = strconv.Atoi(field)
			if err != nil {
				t.Fatal(err)
			}
		}
		seed, mask, slice := n[0], n[1], n[2]
		message := Sprintf("case %d", seed)
		errs := []error{errors.New("err0"), errors.New("err1"), errors.New("err2")}
		child := func(e error) string {
			if e == nil {
				return "-"
			}
			for k, known := range errs {
				if e == known {
					return strconv.Itoa(k)
				}
			}
			t.Fatalf("case %d: unexpected wrapped error %v", i, e)
			return ""
		}
		children := func(es []error) string {
			if es == nil {
				return "nil"
			}
			fields := make([]string, len(es))
			for k, e := range es {
				fields[k] = child(e)
			}
			return strings.Join(fields, ",")
		}
		singleMessage, singleChild, multipleMessage, multipleChildren := GoLeanWrapAccessors(message, mask, slice, errs)
		got := Sprintf("%s:%s:%s:%s|", singleMessage, child(singleChild), multipleMessage, children(multipleChildren))
		var args []any
		format := message
		if len(n) > 3 {
			args = []any{0, 1, 2}
			for j, e := range errs {
				if mask&(1<<j) != 0 {
					args[j] = e
				}
			}
			for _, k := range n[3:] {
				format += Sprintf("/%%[%d]w", k+1)
			}
		}
		describe := func(result error) string {
			if result == nil {
				return "nil"
			}
			message := result.Error()
			switch e := result.(type) {
			case interface{ Unwrap() error }:
				return message + ":single:" + child(e.Unwrap())
			case interface{ Unwrap() []error }:
				return message + ":multiple:" + children(e.Unwrap())
			default:
				return message + ":plain"
			}
		}
		got += strings.Join([]string{
			describe(Errorf(format, args...)),
			describe(GoLeanPrivateErrorf(format, args...)),
			describe(GoLeanPrivateErrorf(message + "/%%")),
			describe(GoLeanPrivateErrorf(message, 1)),
		}, "|")
		if got != want {
			t.Fatalf("case %d (%s): Go %q, Lean %q", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
