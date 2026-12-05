package constraint

import (
	"encoding/gob"
	"os"
	"reflect"
	"testing"
)

func TestGoLeanConstraintParse(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CONSTRAINT_PARSE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct{ Input, Route, Payload string }
	if err := gob.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for row, c := range cases {
		route, payload := "reject", ""
		var want Expr
		var wantErr error = errNotConstraint
		if text, ok := splitGoBuild(c.Input); ok {
			route, payload = "modern", text
			want, wantErr = parseExpr(text)
		} else if text, ok := splitPlusBuild(c.Input); ok {
			route, payload = "legacy", text
			want, wantErr = parsePlusBuildExpr(text)
		}
		if route != c.Route || payload != c.Payload {
			t.Fatalf("row %d: Go split %s %q, Lean %s %q", row, route, payload, c.Route, c.Payload)
		}
		got, gotErr := Parse(c.Input)
		errorsMatch := gotErr == wantErr
		if syntax, ok := wantErr.(*SyntaxError); ok {
			actual, ok := gotErr.(*SyntaxError)
			errorsMatch = ok && *actual == *syntax
		}
		if !reflect.DeepEqual(got, want) || !errorsMatch {
			t.Fatalf("row %d: Parse returned (%v, %v), want (%v, %v)", row, got, gotErr, want, wantErr)
		}
	}
}
