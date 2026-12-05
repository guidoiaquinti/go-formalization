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

func observeRecvParam(expr ast.Expr) (result string, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return recvParam(expr), false
}

func TestGoLeanRecvParam(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_RECV_PARAM_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(expr ast.Expr, projection, want string, wantPanic bool) {
		t.Helper()
		got, panicked := observeRecvParam(expr)
		if panicked != wantPanic || (!panicked && got != want) {
			t.Fatalf("recvParam type %T, profile %q: got %q with panic %t, want %q with panic %t", expr, projection, got, panicked, want, wantPanic)
		}
		if wantPanic {
			fmt.Fprintf(out, "%s~panic\n", projection)
			return
		}
		values := make([]string, len(want))
		for i := range len(want) {
			values[i] = strconv.Itoa(int(want[i]))
		}
		fmt.Fprintf(out, "%s~name:%s\n", projection, strings.Join(values, ","))
	}
	ident := func(name string) {
		t.Helper()
		var projection strings.Builder
		projection.WriteByte('2')
		for i := range len(name) {
			fmt.Fprintf(&projection, " %d", name[i])
		}
		obj := &ast.Object{Kind: ast.Var, Name: "different"}
		emit(&ast.Ident{Name: name, NamePos: 9, Obj: obj}, projection.String(), name, false)
	}

	for _, expr := range []ast.Expr{
		nil,
		(*ast.StarExpr)(nil),
		(*ast.SelectorExpr)(nil),
		&ast.StarExpr{X: ast.NewIdent("T")},
		&ast.ParenExpr{X: ast.NewIdent("T")},
		&ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent("T")},
		&ast.BasicLit{Kind: token.STRING, Value: "\"T\""},
	} {
		emit(expr, "0", "BADPARAM", false)
	}
	emit((*ast.Ident)(nil), "1", "", true)
	for _, name := range []string{"", "BADPARAM", "日本語\x00\xff"} {
		ident(name)
	}
	for i := range 256 {
		ident(string([]byte{byte(i)}))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			name := make([]byte, rng.IntN(33))
			for i := range name {
				name[i] = byte(rng.Uint32())
			}
			ident(string(name))
		}
	}

	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
