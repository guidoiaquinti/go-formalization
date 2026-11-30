package jsontext

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"testing"
)

type wrappedErrorFixture struct {
	Present             bool
	Mode, Kind          int
	Action, Value, Text string
	Want                string
}

type errorProbe struct {
	text  string
	panic bool
	calls int
}

func (e *errorProbe) Error() string {
	if e == nil {
		panic("nil probe")
	}
	e.calls++
	if e.panic {
		panic("callback panic")
	}
	return e.text
}

type sliceError []string

func (e sliceError) Error() string { return e[0] }

func observeWrappedError(f func() string) (out string) {
	defer func() {
		if issue := recover(); issue != nil {
			if _, ok := issue.(runtime.Error); !ok && issue != "nil probe" && issue != "callback panic" {
				panic(issue)
			}
			out = "panic"
		}
	}()
	return fmt.Sprintf("x%x", f())
}

func observeUnwrap(f func() error, want error, kind int) (out string) {
	defer func() {
		if issue := recover(); issue != nil {
			if _, ok := issue.(runtime.Error); !ok {
				panic(issue)
			}
			out = "panic"
		}
	}()
	got := f()
	if kind == 3 {
		original := want.(sliceError)
		if actual, ok := got.(sliceError); !ok || len(actual) != 1 || &original[0] != &actual[0] {
			return "changed identity"
		}
	} else if got != want {
		return "changed identity"
	}
	return strconv.Itoa(kind)
}

func TestGoLeanWrappedErrors(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSONTEXT_WRAPPED_ERRORS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c wrappedErrorFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		probe := &errorProbe{text: c.Text, panic: c.Mode == 2}
		causes := []error{nil, probe, probe, sliceError{c.Text}, (*errorProbe)(nil)}
		cause := causes[c.Mode]
		var e *ioError
		var n *numError
		var s *SyntacticError
		if c.Present {
			e = &ioError{action: c.Action, err: cause}
			n = &numError{accessor: c.Action, value: c.Value, err: cause}
			s = &SyntacticError{Err: cause}
		}
		iou, numu, syntacticu := observeUnwrap(e.Unwrap, cause, c.Mode),
			observeUnwrap(n.Unwrap, cause, c.Mode), observeUnwrap(s.Unwrap, cause, c.Mode)
		if probe.calls != 0 {
			t.Fatalf("case %+v: unwrapping invoked Error", c)
		}
		types := []error{nil, &ioError{}, (*ioError)(nil), fmt.Errorf("wrapped: %w", &ioError{err: io.EOF}), probe}
		formattedIO, formattedNum := observeWrappedError(e.Error), observeWrappedError(n.Error)
		got := fmt.Sprintf("%s %s %s %s %s %t", formattedIO, formattedNum,
			iou, numu, syntacticu, (export{}).IsIOError(types[c.Kind]))
		wantCalls := 0
		if c.Present && (c.Mode == 1 || c.Mode == 2) {
			wantCalls = 2
		}
		if got != c.Want || probe.calls != wantCalls {
			t.Fatalf("case %+v: Go got %q with %d callback calls", c, got, probe.calls)
		}
	}
}
