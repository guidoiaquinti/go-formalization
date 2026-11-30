package json

import (
	"bufio"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type failingClassReader struct{ err error }

func (r failingClassReader) Read([]byte) (int, error) { return 0, r.err }

type customUnsupportedClass struct{}

func (*customUnsupportedClass) Error() string        { return "custom match" }
func (*customUnsupportedClass) Is(target error) bool { return target == errors.ErrUnsupported }

func TestGoLeanErrorClasses(t *testing.T) {
	ordinary := errors.New("test error")
	_, ioFailure := jsontext.NewDecoder(failingClassReader{ordinary}).ReadToken()
	if !export.IsIOError(ioFailure) {
		t.Fatalf("failed to construct native I/O error: %v", ioFailure)
	}
	sem := &SemanticError{Err: ordinary}
	syn := &jsontext.SyntacticError{Err: ordinary}
	wrap := func(e error) error { return fmt.Errorf("wrapper: %w", e) }
	pool := []error{nil, io.EOF, io.ErrUnexpectedEOF, wrap(io.EOF), sem, syn, ioFailure,
		wrap(sem), wrap(syn), wrap(ioFailure), errors.ErrUnsupported,
		wrap(wrap(errors.ErrUnsupported)), ordinary, (*SemanticError)(nil), (*jsontext.SyntacticError)(nil)}
	bit := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}
	octets := func(s string) string {
		cells := make([]string, len(s))
		for i, b := range []byte(s) {
			cells[i] = strconv.Itoa(int(b))
		}
		return strings.Join(cells, ",")
	}
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_ERRORS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 60180
	if override := os.Getenv("GOLEAN_JSONV2_ERRORS_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(bufio.NewReader(f))
	for n := 0; ; n++ {
		var r struct {
			Kind, Variant int
			Legacy        bool
			What, Want    string
		}
		if err := dec.Decode(&r); err == io.EOF && n == count {
			t.Logf("%d pinned error class rows", n)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", n, err)
		}
		original := pool[r.Kind]
		switch r.Variant {
		case 1:
			original = errors.Join(ordinary, wrap(errors.ErrUnsupported))
		case 2:
			original = new(customUnsupportedClass)
		}
		var flags jsonflags.Flags
		if r.Legacy {
			flags.Set(jsonflags.ReportErrorsWithLegacySemantics | 1)
		}
		eof := toUnexpectedEOF(original)
		if eof != original && eof != io.ErrUnexpectedEOF {
			t.Fatalf("row %d: wrong EOF replacement", n)
		}
		wrapped := func() (text string) {
			defer func() {
				if p := recover(); p != nil {
					failure, ok := p.(runtime.Error)
					if !ok || !strings.Contains(failure.Error(), "nil pointer dereference") {
						panic(p)
					}
					text = "nil pointer"
				}
			}()
			result := wrapErrUnsupported(original, r.What)
			if result == original {
				return "="
			}
			if result == nil || errors.Is(result, errors.ErrUnsupported) {
				t.Fatalf("row %d: unsupported was left in error chain", n)
			}
			return octets(result.Error())
		}()

		got := strings.Join([]string{bit(isSemanticError(original)), bit(isSyntacticError(original)), bit(isFatalError(original, flags)), bit(eof != original), wrapped}, "|")
		if got != r.Want {
			t.Fatalf("row %d: Go %s, Lean %s", n, got, r.Want)
		}
	}
}
