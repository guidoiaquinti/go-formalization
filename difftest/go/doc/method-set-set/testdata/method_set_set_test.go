package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanMethodSetSet(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_METHOD_SET_SET_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	wire := func(s string) string {
		parts := make([]string, len(s))
		for i := range len(s) {
			parts[i] = strconv.Itoa(int(s[i]))
		}
		return strings.Join(parts, ",")
	}
	run := func(store, declMode, recvMode, docMode int, preserve bool, name, base, arg string) {
		bit := 0
		if preserve {
			bit = 1
		}
		fmt.Fprintf(w, "%d %d %d %d %d", store, declMode, bit, recvMode, docMode)
		for i, s := range []string{name, base, arg} {
			if i > 0 {
				fmt.Fprint(w, " -9")
			}
			for j := range len(s) {
				fmt.Fprintf(w, " %d", s[j])
			}
		}
		var methods methodSet
		oldDecl := new(ast.FuncDecl)
		old := &Func{Name: name, Decl: oldDecl, Level: 5}
		if store == 4 {
			old.Doc = "old doc"
		}
		other := name + "\xff"
		sentinel := &Func{Name: other}
		if store > 0 {
			methods = methodSet{other: sentinel}
		}
		if store == 2 {
			methods[name] = nil
		}
		if store >= 3 {
			methods[name] = old
		}
		var decl *ast.FuncDecl
		var docGroup *ast.CommentGroup
		var recv *ast.FieldList
		recvWant := ""
		baseExpr := ast.NewIdent(base)
		argExpr := ast.NewIdent(arg)
		switch recvMode {
		case 1:
			recv = &ast.FieldList{}
			recvWant = "BADRECV"
		case 2:
			recv = &ast.FieldList{List: []*ast.Field{nil, nil}}
			recvWant = "BADRECV"
		case 3:
			recv = &ast.FieldList{List: []*ast.Field{nil}}
		case 4:
			recv = &ast.FieldList{List: []*ast.Field{{}}}
			recvWant = "BADRECV"
		case 5:
			recv = &ast.FieldList{List: []*ast.Field{{Type: baseExpr}}}
			recvWant = base
		case 6:
			recv = &ast.FieldList{List: []*ast.Field{{Type: &ast.StarExpr{X: baseExpr}}}}
			recvWant = "*" + base
		case 7:
			recv = &ast.FieldList{List: []*ast.Field{{Type: &ast.IndexExpr{X: baseExpr, Index: argExpr}}}}
			recvWant = base + "[" + arg + "]"
		case 8:
			recv = &ast.FieldList{List: []*ast.Field{{Type: &ast.IndexListExpr{X: baseExpr, Indices: []ast.Expr{argExpr, &ast.StructType{}}}}}}
			recvWant = base + "[" + arg + ", BADPARAM]"
		case 9:
			recv = &ast.FieldList{List: []*ast.Field{{Type: (*ast.IndexExpr)(nil)}}}
		}
		if docMode == 1 {
			docGroup = &ast.CommentGroup{List: []*ast.Comment{{Text: "// new doc"}}}
		}
		if docMode == 2 {
			docGroup = &ast.CommentGroup{List: []*ast.Comment{nil}}
		}
		body := new(ast.BlockStmt)
		if declMode > 0 {
			decl = &ast.FuncDecl{Recv: recv, Doc: docGroup, Body: body}
		}
		if declMode == 2 {
			decl.Name = ast.NewIdent(name)
		}
		wantPanic := declMode < 2 || store != 4 && (store == 0 || recvMode == 3 || recvMode == 9 || docMode == 2)
		replaced := !wantPanic && store != 4
		clear := replaced && !preserve && docGroup != nil
		panicked := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			methods.set(decl, preserve)
			return
		}()
		if panicked != wantPanic {
			t.Fatalf("store=%d decl=%d receiver=%d doc=%d: panic %v, want %v", store, declMode, recvMode, docMode, panicked, wantPanic)
		}
		if decl != nil && ((clear && decl.Doc != nil) || (!clear && decl.Doc != docGroup) || decl.Body != body || decl.Recv != recv) {
			t.Fatal("unexpected AST mutation")
		}
		entry, exists := methods[name]
		if store > 0 && methods[other] != sentinel {
			t.Fatal("unrelated method changed")
		}
		count := 0
		if store > 0 {
			count++
		}
		if replaced || store >= 2 {
			count++
		}
		if len(methods) != count {
			t.Fatal("unexpected map size")
		}
		rendered := "missing"
		if exists && entry == nil {
			rendered = "nil"
		}
		if entry != nil {
			id := 1
			if replaced {
				wantDoc := ""
				if docMode == 1 {
					wantDoc = "new doc\n"
				}
				if entry == old || entry.Name != name || entry.Doc != wantDoc || entry.Decl != decl ||
					entry.Recv != recvWant || entry.Orig != recvWant || entry.Level != 0 {
					t.Fatalf("unexpected method entry %+v", entry)
				}
				id = 2
			} else if entry != old || entry.Decl != oldDecl || entry.Level != 5 || entry.Recv != "" || entry.Orig != "" {
				t.Fatal("old entry changed")
			}
			rendered = fmt.Sprintf("%d:%s:%s:%s:%s:%d", id, wire(entry.Name), wire(entry.Doc), wire(entry.Recv), wire(entry.Orig), entry.Level)
		} else if replaced || store >= 3 || store == 2 && !exists {
			t.Fatal("missing expected map entry")
		}
		status := "ok"
		if panicked {
			status = "panic"
		}
		mutation := "keep"
		if clear {
			mutation = "clear"
		}
		fmt.Fprintf(w, "~%s:%s:%s\n", status, mutation, rendered)
	}
	run(0, 0, 0, 0, false, "", "", "")
	run(4, 1, 0, 1, false, "M", "", "")
	run(4, 2, 3, 2, false, "M", "", "")
	run(1, 2, 3, 1, false, "M", "", "")
	run(1, 2, 9, 1, false, "M", "", "")
	run(0, 2, 6, 1, false, "M", "T", "")
	run(3, 2, 7, 1, false, "M", "T", "U")
	run(2, 2, 8, 1, true, "M", "T", "U")
	run(1, 2, 2, 0, false, "M", "", "")
	run(1, 2, 1, 1, false, "", "", "")
	run(1, 2, 5, 1, false, "\xff", "", "")
	run(1, 2, 6, 0, false, "M", "\x00\xff", "")
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			b := make([]byte, rng.IntN(10))
			for i := range b {
				b[i] = byte(rng.Uint32())
			}
			return string(b)
		}
		for range 20000 {
			run(rng.IntN(5), rng.IntN(3), rng.IntN(10), rng.IntN(3),
				rng.IntN(2) == 0, raw(), raw(), raw())
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
