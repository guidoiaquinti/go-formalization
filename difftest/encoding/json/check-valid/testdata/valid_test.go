package json

import (
	"errors"
	"strings"
	"testing"
)

func TestGoLeanCheckValid(t *testing.T) {
	var walk func(string)
	walk = func(ws string) {
		for mode, input := range []string{ws, ws + "!", ws + "null" + ws, "null" + ws + "true"} {
			err := checkValid([]byte(input))
			if mode == 2 {
				if err != nil {
					t.Fatalf("%q: unexpected error %v", input, err)
				}
				continue
			}
			var syntax *SyntaxError
			if !errors.As(err, &syntax) {
				t.Fatalf("%q: got %v, want syntax error", input, err)
			}
			switch mode {
			case 0:
				if syntax.Offset != int64(len(ws)) || syntax.Error() != "unexpected end of JSON input" {
					t.Fatalf("%q: error %v at %d, want EOF at %d", input, syntax, syntax.Offset, len(ws))
				}
			case 1:
				if syntax.Offset != int64(len(ws)+1) || !strings.Contains(syntax.Error(), "looking for beginning of value") {
					t.Fatalf("%q: error %v at %d, want value error", input, syntax, syntax.Offset)
				}
			case 3:
				if syntax.Offset != int64(len("null")+len(ws)+1) || !strings.Contains(syntax.Error(), "after top-level value") {
					t.Fatalf("%q: error %v at %d, want trailing error", input, syntax, syntax.Offset)
				}
			}
		}
		if len(ws) < 4 {
			for _, ch := range " \t\r\n" {
				walk(ws + string(ch))
			}
		}
	}
	walk("")
}
