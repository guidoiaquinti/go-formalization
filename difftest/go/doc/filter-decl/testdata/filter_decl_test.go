package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func observeFilterDecl(r *reader, decl ast.Decl) (outcome string) {
	defer func() {
		if recover() != nil {
			outcome = "panic"
		}
	}()
	if r.filterDecl(decl) {
		return "keep"
	}
	return "drop"
}

func TestGoLeanFilterDecl(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_FILTER_DECL_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(f)
	emit := func(row []int) {
		for i, value := range row {
			if i != 0 {
				fmt.Fprint(out, " ")
			}
			fmt.Fprint(out, value)
		}
		var decl ast.Decl
		var backing []ast.Spec
		ids := make(map[ast.Spec]int)
		expected := "drop"
		var expectedSlots []int
		expectedLen := 0
		switch row[0] {
		case 0:
			if len(row) > 1 {
				decl = (*ast.BadDecl)(nil)
			}
		case 1:
			decl = (*ast.GenDecl)(nil)
			expected = "panic"
		case 2:
			decl = (*ast.FuncDecl)(nil)
			expected = "panic"
		case 3:
			decl = &ast.FuncDecl{}
			expected = "panic"
		case 4:
			raw := make([]byte, len(row)-1)
			for i, value := range row[1:] {
				raw[i] = byte(value)
			}
			decl = &ast.FuncDecl{Name: ast.NewIdent(string(raw))}
			if token.IsExported(string(raw)) {
				expected = "keep"
			}
		default:
			constant := row[0] == 6
			kind := token.VAR
			if constant {
				kind = token.CONST
			}
			if row[1] == 1 {
				backing = make([]ast.Spec, len(row)-3)
			}
			expectedSlots = make([]int, len(backing))
			for i, cell := range row[3:] {
				switch cell {
				case 2:
					backing[i] = &ast.ImportSpec{}
				case 3:
					backing[i] = (*ast.ValueSpec)(nil)
				default:
					name := "hidden"
					if cell == 1 {
						name = "Exported"
					}
					backing[i] = &ast.ValueSpec{
						Names: []*ast.Ident{ast.NewIdent(name)}, Type: ast.NewIdent("int"),
						Values: []ast.Expr{&ast.BasicLit{Kind: token.INT, Value: "1"}},
					}
				}
				ids[backing[i]] = i + 1
				expectedSlots[i] = i + 1
			}
			length := row[2]
			expectedLen = length
			decl = &ast.GenDecl{Tok: kind, Specs: backing[:length]}
			accepted := 0
			cells := row[3 : 3+length]
			for _, cell := range cells {
				if constant && (cell == 2 || cell == 3) {
					expected = "panic"
					break
				}
			}
			if expected != "panic" {
				for i, cell := range cells {
					if cell == 3 {
						expected = "panic"
						break
					}
					if cell == 1 || cell == 2 {
						expectedSlots[accepted] = i + 1
						accepted++
					}
				}
			}
			if expected != "panic" {
				expectedLen = accepted
				if accepted > 0 {
					expected = "keep"
				}
			}
		}

		var r reader
		outcome := observeFilterDecl(&r, decl)
		if outcome != expected {
			t.Fatalf("row %v: outcome %q, want %q", row, outcome, expected)
		}
		if gen, ok := decl.(*ast.GenDecl); ok && gen != nil {
			if len(gen.Specs) != expectedLen || cap(gen.Specs) != cap(backing) || (gen.Specs == nil) != (backing == nil) {
				t.Fatalf("row %v: invalid header, want length %d", row, expectedLen)
			}
			payload := "nil"
			if backing != nil {
				slots := make([]string, len(backing))
				for i, spec := range backing {
					id := ids[spec]
					if spec == (*ast.ValueSpec)(nil) {
						// A panic-triggering nil value can never move.
						id = 0
						if row[i+3] == 3 {
							id = i + 1
						}
					}
					if id != expectedSlots[i] {
						t.Fatalf("row %v: backing[%d] identity %d, want %d", row, i, id, expectedSlots[i])
					}
					slots[i] = strconv.Itoa(id)
				}
				payload = strings.Join(slots, ",")
			}
			fmt.Fprintf(out, "~%s:%d:%s\n", outcome, len(gen.Specs), payload)
		} else {
			fmt.Fprintf(out, "~%s:-\n", outcome)
		}
	}
	fixed := [][]int{
		{0}, {0, 1}, {1}, {2}, {3}, {4}, {4, 'A', 255}, {4, 206, 169},
		{5, 0, 0}, {5, 1, 0, 3}, {5, 1, 4, 0, 2, 3, 1}, {6, 1, 4, 0, 1, 2, 1},
	}
	for _, row := range fixed {
		emit(row)
	}
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			if rng.IntN(2) == 0 {
				row := []int{4}
				for range rng.IntN(12) {
					row = append(row, rng.IntN(256))
				}
				emit(row)
				continue
			}
			count := rng.IntN(15)
			row := []int{5 + rng.IntN(2), 1, rng.IntN(count + 1)}
			for range count {
				row = append(row, rng.IntN(4))
			}
			emit(row)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
