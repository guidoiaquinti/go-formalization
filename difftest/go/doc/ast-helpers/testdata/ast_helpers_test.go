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

func projectFields(expr ast.Expr, original []*ast.Field, ids map[*ast.Field]int) (out string) {
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	list, isStruct := fields(expr)
	if list == nil {
		return fmt.Sprintf("%t:%d:nil", isStruct, cap(list))
	}
	if cap(list) > 0 && (cap(original) == 0 || &list[:cap(list)][0] != &original[:cap(original)][0]) {
		return "different backing"
	}
	labels := make([]string, len(list))
	for i, field := range list {
		id, ok := ids[field]
		if !ok {
			return "unrecognized field"
		}
		labels[i] = strconv.Itoa(id)
	}
	return fmt.Sprintf("%t:%d:%s", isStruct, cap(list), strings.Join(labels, ","))
}

func projectCopy(t *testing.T, expr ast.Expr, pos token.Pos, qualifier, member *ast.Ident) (out string) {
	t.Helper()
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	projection := func(id *ast.Ident) string {
		if id == qualifier || id == member || id.Obj != nil {
			t.Fatalf("copied identifier retained a source pointer or object")
		}
		return fmt.Sprintf("%s:%d", id.Name, id.NamePos)
	}
	got := copyConstType(expr, pos)
	second := copyConstType(expr, pos)
	switch node := got.(type) {
	case nil:
		return "nil"
	case *ast.Ident:
		if node == second {
			t.Fatal("identifier reused across calls")
		}
		return "i:" + projection(node)
	case *ast.SelectorExpr:
		x, ok := node.X.(*ast.Ident)
		next, fresh := second.(*ast.SelectorExpr)
		if !ok || !fresh || node == expr || node == next || x == node.Sel ||
			node.X == next.X || node.Sel == next.Sel {
			t.Fatal("selector or identifiers did not have fresh identity")
		}
		return "s:" + projection(x) + ":" + projection(node.Sel)
	default:
		return fmt.Sprintf("unexpected expression %T", got)
	}
}

func TestGoLeanASTHelpers(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_AST_HELPERS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(kind, state, copyKind int, pos, oldPos, selPos token.Pos, name, selected, spare int, entries []int) {
		t.Helper()
		var typ ast.Expr = &ast.StarExpr{X: ast.NewIdent("T")}
		var backing []*ast.Field
		ids := map[*ast.Field]int{nil: -1}
		byLabel := make(map[int]*ast.Field)
		var fieldList *ast.FieldList
		if state >= 2 {
			fieldList = &ast.FieldList{Opening: 10, Closing: 20}
		}
		if state >= 3 {
			backing = make([]*ast.Field, len(entries), len(entries)+spare)
			for i, label := range entries {
				if label < 0 {
					continue
				}
				field := byLabel[label]
				if field == nil {
					field = &ast.Field{Type: ast.NewIdent("T" + strconv.Itoa(label))}
					byLabel[label] = field
					ids[field] = label
				}
				backing[i] = field
			}
			fieldList.List = backing
		}
		if kind == 1 {
			var node *ast.StructType
			if state != 0 {
				node = &ast.StructType{Fields: fieldList}
			}
			typ = node
		} else if kind == 2 {
			var node *ast.InterfaceType
			if state != 0 {
				node = &ast.InterfaceType{Methods: fieldList}
			}
			typ = node
		} else if name%2 == 0 {
			typ = nil
		}
		wantFields := fmt.Sprintf("%t:0:nil", kind == 1)
		if kind != 0 && state == 0 {
			wantFields = "panic"
		} else if kind != 0 && state >= 3 {
			labels := make([]string, len(entries))
			for i, entry := range entries {
				labels[i] = strconv.Itoa(entry)
			}
			wantFields = fmt.Sprintf("%t:%d:%s", kind == 1, len(entries)+spare, strings.Join(labels, ","))
		}
		if got := projectFields(typ, backing, ids); got != wantFields {
			t.Fatalf("fields kind=%d state=%d entries=%v: got %q, want %q", kind, state, entries, got, wantFields)
		}
		firstName, secondName := "T"+strconv.Itoa(name), "T"+strconv.Itoa(selected)
		qualifier := &ast.Ident{Name: firstName, NamePos: oldPos, Obj: &ast.Object{Kind: ast.Typ, Name: firstName}}
		member := &ast.Ident{Name: secondName, NamePos: selPos, Obj: &ast.Object{Kind: ast.Typ, Name: secondName}}
		if qualifier.Name == member.Name && qualifier.NamePos == member.NamePos {
			member = qualifier
		}
		beforeQualifier, beforeMember := *qualifier, *member
		var copyInput ast.Expr
		wantCopy := "nil"
		switch copyKind {
		case 0:
			if selected%2 == 0 {
				copyInput = &ast.ParenExpr{X: qualifier}
			}
		case 1:
			copyInput = qualifier
			wantCopy = fmt.Sprintf("i:%s:%d", firstName, pos)
		case 2:
			copyInput = &ast.SelectorExpr{X: qualifier, Sel: member}
			wantCopy = fmt.Sprintf("s:%s:%d:%s:0", firstName, pos, secondName)
		case 3:
			copyInput = &ast.SelectorExpr{X: &ast.ParenExpr{X: qualifier}, Sel: member}
		case 4:
			copyInput = (*ast.Ident)(nil)
			wantCopy = "panic"
		case 5:
			copyInput = (*ast.SelectorExpr)(nil)
			wantCopy = "panic"
		case 6:
			copyInput = &ast.SelectorExpr{X: (*ast.Ident)(nil), Sel: member}
			wantCopy = "panic"
		case 7:
			copyInput = &ast.SelectorExpr{X: qualifier}
			wantCopy = "panic"
		case 8:
			copyInput = &ast.SelectorExpr{}
		}
		if got := projectCopy(t, copyInput, pos, qualifier, member); got != wantCopy {
			t.Fatalf("copyConstType kind=%d pos=%d: got %q, want %q", copyKind, pos, got, wantCopy)
		}
		if *qualifier != beforeQualifier || *member != beforeMember {
			t.Fatal("copyConstType modified an input identifier")
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d", kind, state, cap(backing), copyKind, pos, oldPos, selPos, name, selected)
		for _, label := range entries {
			fmt.Fprintf(out, " %d", label)
		}
		fmt.Fprintf(out, "~%s | %s\n", wantFields, wantCopy)
	}
	for kind := range 3 {
		for state := range 5 {
			for copyKind := range 9 {
				var entries []int
				if state == 4 {
					entries = []int{8, -1, 8, 2}
				}
				emit(kind, state, copyKind, 23, 11, 11, 5, 5, 3, entries)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			kind, state, copyKind := rng.IntN(3), rng.IntN(5), rng.IntN(9)
			var entries []int
			if state == 4 {
				entries = make([]int, rng.IntN(24)+1)
				for i := range entries {
					entries[i] = rng.IntN(6) - 1
				}
			}
			position := token.Pos(int(rng.Uint64()))
			emit(kind, state, copyKind, position, token.Pos(rng.IntN(1000)), token.Pos(rng.IntN(1000)),
				rng.IntN(10000), rng.IntN(10000), rng.IntN(7), entries)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
