package types

import (
	"bufio"
	"fmt"
	"go/token"
	. "internal/types/errors"
	"os"
	"testing"
)

func TestGoLeanTypesCheckerTypeArgumentCount(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_TYPE_ARGUMENT_COUNT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	source := fs.AddFile("arity.go", -1, 150)
	for _, name := range []string{"T", "pkg.Box", "Ω", "Vec9"} {
		for _, pos := range []token.Pos{token.NoPos, source.Pos(0), source.Pos(78)} {
			for _, counts := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}, {3, 1}, {2, 4}, {12, 12}, {99, 100}, {100, 99}} {
				for _, present := range []int{0, 1} {
					want, got := counts[0], counts[1]
					var diagnostics []Error
					var check *Checker
					if present == 1 {
						check = NewChecker(&Config{Error: func(err error) {
							diagnostics = append(diagnostics, err.(Error))
						}}, fs, NewPackage("probe/arity", "arity"), nil)
					}
					var valid bool
					outcome := func() (panicValue any) {
						defer func() { panicValue = recover() }()
						valid = check.validateTArgLen(pos, name, want, got)
						return nil
					}()
					expected := "ok"
					if got != want {
						lead := "not enough"
						if got > want {
							lead = "too many"
						}
						msg := fmt.Sprintf("%s type arguments for type %s: have %d, want %d", lead, name, got, want)
						if present == 0 {
							expected = fmt.Sprintf("panic: %d: %s", pos, msg)
						} else {
							expected = fmt.Sprintf("WrongTypeArgCount@%d: %s", pos, msg)
						}
					}
					observed := "ok"
					switch {
					case outcome != nil && len(diagnostics) == 0 && !valid:
						if _, ok := outcome.(string); !ok {
							t.Fatalf("unexpected panic type %T", outcome)
						}
						observed = fmt.Sprintf("panic: %s", outcome)
					case outcome == nil && len(diagnostics) == 1 && !valid:
						d := diagnostics[0]
						if d.go116code != WrongTypeArgCount || d.go116start != pos || d.go116end != pos ||
							d.Soft || check.firstErr == nil {
							t.Fatalf("wrong diagnostic metadata for position %d: %+v", pos, d)
						}
						observed = fmt.Sprintf("WrongTypeArgCount@%d: %s", d.Pos, d.Msg)
					case outcome == nil && len(diagnostics) == 0 && valid:
					default:
						t.Fatalf("unexpected result for %q %v: %v, %v, %v", name, counts, valid, outcome, diagnostics)
					}
					if observed != expected {
						t.Fatalf("got %q, want %q", observed, expected)
					}
					fmt.Fprintf(rows, "%d %d %d %d", present, pos, want, got)
					for _, cp := range name {
						fmt.Fprintf(rows, " %d", cp)
					}
					fmt.Fprintf(rows, "|%s\n", observed)
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
