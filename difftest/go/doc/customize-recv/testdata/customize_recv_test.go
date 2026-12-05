package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func observeCustomizeRecv(input *Func, name string, embedded bool, level int) (out *Func, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return customizeRecv(input, name, embedded, level), false
}

func customizeRecvWire(text string) string {
	raw := make([]string, len(text))
	for i := range len(text) {
		raw[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(raw, ",")
}

func TestGoLeanCustomizeRecv(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_CUSTOMIZE_RECV_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(shape int, embedded bool, level, position int, name string) {
		t.Helper()
		var input *Func
		var field *ast.Field
		var list *ast.FieldList
		var decl *ast.FuncDecl
		pos := token.Pos(position)
		if shape != 0 {
			input = &Func{Doc: "old documentation", Name: "F", Recv: "old receiver",
				Orig: "original receiver", Level: 14, Examples: []*Example{{Name: "example"}}}
		}
		if shape >= 2 {
			decl = &ast.FuncDecl{Doc: &ast.CommentGroup{}, Name: ast.NewIdent("F"),
				Type: &ast.FuncType{}, Body: &ast.BlockStmt{}}
			input.Decl = decl
		}
		if shape >= 3 {
			list = &ast.FieldList{Opening: 12, Closing: 55}
			decl.Recv = list
		}
		if shape == 4 {
			list.List = []*ast.Field{nil, nil}
		}
		if shape == 5 {
			list.List = []*ast.Field{nil}
		}
		if shape >= 6 {
			field = &ast.Field{Doc: &ast.CommentGroup{}, Names: []*ast.Ident{ast.NewIdent("r")},
				Tag: &ast.BasicLit{Value: "\"tag\""}, Comment: &ast.CommentGroup{}}
			list.List = []*ast.Field{field}
			switch shape {
			case 7:
				field.Type = (*ast.Ident)(nil)
			case 8:
				field.Type = (*ast.StarExpr)(nil)
			case 9:
				field.Type = &ast.Ident{NamePos: pos, Name: "T"}
			case 10:
				field.Type = &ast.StarExpr{Star: pos, X: ast.NewIdent("T")}
			case 11:
				field.Type = &ast.ParenExpr{Lparen: pos, X: &ast.StarExpr{X: ast.NewIdent("T")}}
			case 12:
				field.Type = &ast.StarExpr{Star: pos}
			}
		}
		var oldType ast.Expr
		if field != nil {
			oldType = field.Type
		}
		got, panicked := observeCustomizeRecv(input, name, embedded, level)
		observation := ""
		switch {
		case shape == 0:
			if panicked || got != nil {
				t.Fatal("nil function did not return nil")
			}
			observation = "nil"
		case shape <= 4:
			if panicked || got != input {
				t.Fatalf("guard shape %d returned different function", shape)
			}
			observation = "unchanged:1"
		case shape <= 8:
			if !panicked {
				t.Fatalf("malformed receiver shape %d unexpectedly returned", shape)
			}
			observation = "panic"
		default:
			if panicked || got == nil || got.Decl == nil || got.Decl.Recv == nil ||
				len(got.Decl.Recv.List) != 1 || got.Decl.Recv.List[0] == nil {
				t.Fatalf("shape %d produced no receiver copy", shape)
			}
			newList := got.Decl.Recv
			newField := newList.List[0]
			fresh := got != input && got.Decl != decl && newList != list &&
				&newList.List[0] != &list.List[0] && newField != field
			shared := got.Doc == input.Doc && got.Name == input.Name && got.Orig == input.Orig &&
				len(got.Examples) == 1 && &got.Examples[0] == &input.Examples[0] &&
				got.Decl.Doc == decl.Doc && got.Decl.Name == decl.Name &&
				got.Decl.Type == decl.Type && got.Decl.Body == decl.Body &&
				newList.Opening == list.Opening && newList.Closing == list.Closing &&
				newField.Tag == field.Tag && newField.Doc == field.Doc && newField.Comment == field.Comment &&
				len(newField.Names) == len(field.Names) && &newField.Names[0] == &field.Names[0]
			var id *ast.Ident
			starPos := "-"
			wantPointer := !embedded && (shape == 10 || shape == 12)
			switch expr := newField.Type.(type) {
			case *ast.StarExpr:
				id, _ = expr.X.(*ast.Ident)
				starPos = strconv.Itoa(int(expr.Star))
			case *ast.Ident:
				id = expr
			}
			wantNamePos := pos
			wantRecv := name
			if wantPointer {
				wantNamePos++
				wantRecv = "*" + name
			}
			if !fresh || !shared || id == nil || id.NamePos != wantNamePos || id.Name != name ||
				id.Obj != nil || (starPos != "-") != wantPointer || got.Level != level ||
				got.Recv != wantRecv || (wantPointer && starPos != strconv.Itoa(position)) {
				t.Fatalf("shape %d position %d: unexpected copy", shape, position)
			}
			observation = fmt.Sprintf("copy:%t:%t:%s:%d:%s:%s:%d", fresh, shared, starPos,
				id.NamePos, customizeRecvWire(id.Name), customizeRecvWire(got.Recv), got.Level)
		}
		if input != nil && (input.Decl != decl || input.Recv != "old receiver" ||
			input.Orig != "original receiver" || input.Level != 14) {
			t.Fatal("customizeRecv mutated the original function")
		}
		if decl != nil && decl.Recv != list {
			t.Fatal("customizeRecv mutated the original declaration")
		}
		if field != nil && (list.List[0] != field || field.Type != oldType) {
			t.Fatal("customizeRecv mutated the original receiver")
		}
		embeddedFlag := 0
		if embedded {
			embeddedFlag = 1
		}
		fmt.Fprintf(out, "%d %d %d %d", shape, embeddedFlag, level, position)
		for i := range len(name) {
			fmt.Fprintf(out, " %d", name[i])
		}
		fmt.Fprintf(out, "~%s\n", observation)
	}
	for shape := range 13 {
		emit(shape, false, -9, 0, "X\x00\xff")
	}
	emit(10, false, math.MaxInt, math.MaxInt, "")
	emit(10, true, math.MinInt, math.MinInt, "*T")
	emit(11, true, 0, -1, "名前")
	for i := range 256 {
		emit(9+i%4, i%2 == 0, i, 19, string([]byte{byte(i)}))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			name := make([]byte, rng.IntN(21))
			for i := range name {
				name[i] = byte(rng.Uint32())
			}
			emit(rng.IntN(13), rng.IntN(2) != 0, int(rng.Uint64()), int(rng.Uint64()), string(name))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
