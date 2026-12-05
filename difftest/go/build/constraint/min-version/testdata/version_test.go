package constraint

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanMinVersion(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_MIN_VERSION_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var data struct {
		Tags  []string
		Cases []struct {
			Tree          []int
			Sign, Want    int
			WantGoVersion string
		}
	}
	if err := gob.NewDecoder(file).Decode(&data); err != nil {
		t.Fatal(err)
	}
	for row, c := range data.Cases {
		var stack []Expr
		for _, token := range c.Tree {
			n := len(stack)
			switch token {
			case -4:
				stack = append(stack, nil)
			case -1:
				stack[n-1] = &NotExpr{X: stack[n-1]}
			case -2:
				stack = append(stack[:n-2], &AndExpr{X: stack[n-2], Y: stack[n-1]})
			case -3:
				stack = append(stack[:n-2], &OrExpr{X: stack[n-2], Y: stack[n-1]})
			default:
				stack = append(stack, &TagExpr{Tag: data.Tags[token]})
			}
		}
		if got := minVersion(stack[0], c.Sign); got != c.Want {
			t.Fatalf("row %d: sign %d, tree %v: Go %d, Lean %d", row, c.Sign, c.Tree, got, c.Want)
		}
		if got := GoVersion(stack[0]); got != c.WantGoVersion {
			t.Fatalf("row %d: tree %v: GoVersion %q, Lean %q", row, c.Tree, got, c.WantGoVersion)
		}
	}
}
