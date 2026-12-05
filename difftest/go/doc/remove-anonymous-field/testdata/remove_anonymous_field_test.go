package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanRemoveAnonymousField(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_REMOVE_ANONYMOUS_FIELD_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	run := func(mode int, incomplete bool, length int, name string, keys ...int) {
		fmt.Fprintf(w, "%d %d %d", mode, bit(incomplete), length)
		for i := range len(name) {
			fmt.Fprintf(w, " %d", name[i])
		}
		fmt.Fprint(w, " -9")
		for _, key := range keys {
			fmt.Fprintf(w, " %d", key)
		}
		var node *ast.InterfaceType
		if mode != 0 {
			node = &ast.InterfaceType{Incomplete: incomplete}
		}
		var original *ast.FieldList
		if mode >= 2 {
			original = &ast.FieldList{}
			node.Methods = original
		}
		var backing []*ast.Field
		identities := map[*ast.Field]int{nil: 0}
		if mode >= 3 {
			backing = make([]*ast.Field, len(keys))
			pool := map[int]*ast.Field{}
			for i, key := range keys {
				if key < 0 {
					continue
				}
				current := pool[key]
				if current == nil {
					current = new(ast.Field)
					if key%2 == 1 {
						current.Names = []*ast.Ident{nil}
					}
					switch key / 2 {
					case 0:
						current.Type = ast.NewIdent(name)
					case 1:
						current.Type = ast.NewIdent(name + "\xff")
					case 2:
						current.Type = &ast.StarExpr{X: &ast.IndexExpr{X: ast.NewIdent(name)}}
					case 3:
						current.Type = &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent(name)}
					case 4:
						current.Type = &ast.SelectorExpr{X: &ast.ParenExpr{X: ast.NewIdent("pkg")}, Sel: ast.NewIdent(name)}
					case 5:
						current.Type = nil
					case 6:
						current.Type = (*ast.Ident)(nil)
					default:
						current.Type = &ast.ParenExpr{X: &ast.IndexListExpr{X: ast.NewIdent(name)}}
					}
					pool[key] = current
					identities[current] = key + 1
				}
				backing[i] = current
			}
			original.List = backing[:length]
		}
		expected := append([]*ast.Field(nil), backing...)
		write := 0
		wantPanic := mode < 2
		if mode == 3 {
			for i, key := range keys[:length] {
				if key < 0 || key == 12 {
					wantPanic = true
					break
				}
				matches := false
				if key%2 == 0 {
					switch key / 2 {
					case 0, 2, 3, 7:
						matches = true
					case 4, 5:
						matches = name == ""
					}
				}
				if !matches {
					expected[write] = backing[i]
					write++
				}
			}
		}
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			removeAnonymousField(name, node)
			return
		}()
		if failed != wantPanic {
			t.Fatalf("panic=%v want %v", failed, wantPanic)
		}
		status := "ok"
		if failed {
			status = "panic"
		}
		if node == nil {
			fmt.Fprintf(w, "~%s:nil\n", status)
			return
		}
		wantLength := write
		if failed {
			wantLength = length
		}
		wantIncomplete := incomplete || !failed && write < length
		if node.Methods != original || node.Incomplete != wantIncomplete {
			t.Fatal("interface metadata changed unexpectedly")
		}
		if original == nil {
			fmt.Fprintf(w, "~%s:%d:nil\n", status, bit(node.Incomplete))
			return
		}
		if len(original.List) != wantLength || cap(original.List) != len(backing) || (original.List == nil) != (backing == nil) {
			t.Fatal("slice header differs")
		}
		if len(backing) > 0 && &original.List[:cap(original.List)][0] != &backing[0] {
			t.Fatal("backing array replaced")
		}
		for i, want := range expected {
			if backing[i] != want {
				t.Fatalf("backing pointer %d differs", i)
			}
		}
		fmt.Fprintf(w, "~%s:%d:%d:", status, bit(node.Incomplete), len(original.List))
		if backing == nil {
			fmt.Fprintln(w, "nil")
			return
		}
		for i, value := range backing {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprint(w, identities[value])
		}
		fmt.Fprintln(w)
	}
	run(0, false, 0, "T")
	run(1, true, 0, "T")
	run(2, false, 0, "T")
	run(3, false, 0, "T")
	run(3, false, 4, "T", 0, 4, 6, 14, 2)
	run(3, true, 3, "T", 1, 2, 1, 7)
	run(3, false, 4, "", 8, 10, 2, 11)
	run(3, false, 5, "T", 0, 2, -1, 4, 10, 5)
	run(3, false, 4, "T", 0, 2, 12, 4, 7)
	run(3, false, 3, "T", 0, 13, 4)
	run(3, false, 4, "\x00\xff", 3, 6, 7, 9)
	run(3, false, 1, "T", 0)
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			name := make([]byte, rng.IntN(10))
			for i := range name {
				name[i] = byte(rng.Uint32())
			}
			mode := 3
			if rng.IntN(8) == 0 {
				mode = rng.IntN(3)
			}
			var keys []int
			if mode == 3 {
				keys = make([]int, rng.IntN(13))
				for i := range keys {
					keys[i] = rng.IntN(17) - 1
				}
			}
			run(mode, rng.IntN(2) == 0, rng.IntN(len(keys)+1), string(name), keys...)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
