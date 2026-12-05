package constraint

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanAppendSplit(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SPLIT_AND_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Prefix, Tree, Want []int
	}
	if err := gob.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for _, profile := range []struct {
		name     string
		split    func([]Expr, Expr) []Expr
		branch   func(Expr, Expr) Expr
		opposite func(Expr, Expr) Expr
	}{
		{"and", appendSplitAnd, and, or},
		{"or", appendSplitOr, or, and},
	} {
		t.Run(profile.name, func(t *testing.T) {
			var leaves [10]Expr
			for i := 1; i < len(leaves); i++ {
				tag := &TagExpr{Tag: "same"}
				switch i % 3 {
				case 0:
					leaves[i] = profile.opposite(profile.branch(tag, nil), tag)
				case 1:
					leaves[i] = tag
				case 2:
					leaves[i] = &NotExpr{X: profile.branch(tag, nil)}
				}
			}
			for row, c := range cases {
				var stack []Expr
				for _, token := range c.Tree {
					if token == -1 {
						n := len(stack)
						branch := profile.branch(stack[n-2], stack[n-1])
						stack = append(stack[:n-2], branch)
					} else {
						stack = append(stack, leaves[token])
					}
				}
				prefix := make([]Expr, 0, len(c.Prefix)+3)
				for _, id := range c.Prefix {
					prefix = append(prefix, leaves[id])
				}
				got := profile.split(prefix, stack[0])
				if len(got) != len(c.Want) {
					t.Fatalf("row %d: got length %d, want %d", row, len(got), len(c.Want))
				}
				for i, id := range c.Want {
					if got[i] != leaves[id] {
						t.Fatalf("row %d: wrong expression reference at index %d", row, i)
					}
				}
			}
		})
	}
}
