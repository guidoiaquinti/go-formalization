package jsontext

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type terminalCheckReader struct{}

func (terminalCheckReader) Read([]byte) (int, error) { return 0, io.ErrClosedPipe }

func nextErrorClass(err error) string {
	var syntax *SyntacticError
	switch {
	case err == nil:
		return "ok"
	case err == io.EOF:
		return "EOF"
	case errors.Is(err, io.ErrClosedPipe):
		return "read"
	case errors.As(err, &syntax):
		return "syntax"
	default:
		return err.Error()
	}
}

func TestGoLeanCheckNextValue(t *testing.T) {
	cases := []struct {
		input           string
		prefix          bool
		failRead        bool
		nonfinal, final string
	}{
		{"", false, false, "EOF", "EOF"},
		{" \r\n\t", false, false, "EOF", "EOF"},
		{" true", false, false, "ok", "ok"},
		{" true false", false, false, "ok", "syntax"},
		{" true ]", false, false, "ok", "syntax"},
		{" [1,2]", false, false, "ok", "ok"},
		{" [1,]", false, false, "syntax", "syntax"},
		{" \"\\q\"", false, false, "syntax", "syntax"},
		{" ,false", false, false, "syntax", "syntax"},
		{"null true", true, false, "ok", "ok"},
		{"null", true, false, "EOF", "EOF"},
		{" ", false, true, "read", "read"},
		{" true ", false, true, "ok", "read"},
		{" [1,", false, true, "read", "read"},
	}
	for _, c := range cases {
		for _, last := range []bool{false, true} {
			for _, cached := range []bool{false, true} {
				var rd io.Reader = strings.NewReader(c.input)
				if c.failRead {
					rd = io.MultiReader(rd, terminalCheckReader{})
				}
				dec := NewDecoder(rd)
				if c.prefix {
					if _, err := dec.ReadValue(); err != nil {
						t.Fatal(err)
					}
				}
				offset := dec.InputOffset()
				if cached {
					dec.PeekKind()
				}
				want := c.nonfinal
				if last {
					want = c.final
				}
				err := dec.s.CheckNextValue(last)
				if got := nextErrorClass(err); got != want {
					t.Fatalf("input %q last=%v cached=%v: %s, expected %s", c.input, last, cached, got, want)
				}
				if dec.InputOffset() != offset || dec.s.peekPos != 0 || dec.s.peekErr != nil {
					t.Fatalf("input %q advanced or retained peek state", c.input)
				}
				if c.nonfinal == "ok" {
					if _, err := dec.ReadValue(); err != nil {
						t.Fatalf("input %q could not read after check: %v", c.input, err)
					}
				}
			}
		}
	}
	t.Logf("%d direct cases passed", len(cases)*4)
}
