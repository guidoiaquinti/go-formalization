package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerLiterals(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_LITERALS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	var diagnostics []Error
	newCheck := func(width int) (*Checker, *token.FileSet) {
		fs := token.NewFileSet()
		pkg := NewPackage("probe/consts", "consts")
		file, err := parser.ParseFile(fs, "decls.go", "package consts; const K = 9; var V int", 0)
		if err != nil {
			t.Fatal(err)
		}
		check := NewChecker(&Config{GoVersion: "go1.27", Sizes: &StdSizes{WordSize: int64(width / 8), MaxAlign: 8},
			Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }}, fs, pkg, nil)
		if err := check.Files([]*ast.File{file}); err != nil {
			t.Fatal(err)
		}
		check.scope = pkg.Scope()
		check.usedVars = make(map[*Var]bool)
		check.usedPkgNames = make(map[*PkgName]bool)
		check.version = go1_27
		return check, fs
	}
	// Rebase each parsed expression on its own token.FileSet entry, keeping the
	// checker's declaration scope and resettable diagnostic buffer.
	parse := func(fs *token.FileSet, text string) ast.Expr {
		t.Helper()
		expr, err := parser.ParseExprFrom(fs, "expr.go", text, 0)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		diagnostics = diagnostics[:0]
		return expr
	}
	flag := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	emitArray := func(width int, check *Checker, fs *token.FileSet, text string, tag int, n uint64, negative, integral, intKind, eligible bool) {
		t.Helper()
		e := parse(fs, text)
		check.firstErr = nil
		limit := uint64(1) << (width - 1)
		valid := tag == 0 && !negative && integral && eligible && n < limit
		want := "ok:" + strconv.FormatUint(n, 10)
		got := check.arrayLength(e)
		if valid {
			if got != int64(n) || len(diagnostics) != 0 {
				t.Fatalf("length %q: got %d %v want %d", text, got, diagnostics, n)
			}
		} else {
			prefix, category := "array length", "integer"
			if tag == 1 {
				prefix, category = "undefined array length", "undefined"
			} else if tag == 2 || intKind {
				prefix, category = "invalid array length", "invalid"
			} else if tag == 3 {
				category = "constant"
			}
			if got != -1 || len(diagnostics) != 1 || diagnostics[0].go116code != InvalidArrayLen ||
				fs.Position(diagnostics[0].Pos).Offset != 0 || !strings.HasPrefix(diagnostics[0].Msg, prefix) ||
				category == "integer" && !strings.HasSuffix(diagnostics[0].Msg, "must be integer") ||
				category == "constant" && !strings.HasSuffix(diagnostics[0].Msg, "must be constant") {
				t.Fatalf("length %q: got %d %v want %s at start", text, got, diagnostics, category)
			}
			want = category + ":0"
		}
		number := strconv.FormatUint(n, 10)
		if negative {
			number = "-" + number
		}
		fmt.Fprintf(rows, "0 %d %d %s %d %d %d|%s\n", width, tag, number, flag(integral), flag(intKind), flag(eligible), want)
	}
	type arraySeed struct {
		expr                             string
		tag                              int
		n                                uint64
		neg, integral, intKind, eligible bool
	}
	arrayEdges := []arraySeed{
		{"0", 0, 0, false, true, true, true}, {"K", 0, 9, false, true, true, true}, {"V", 2, 0, false, false, false, false},
		{"Missing", 1, 0, false, false, false, false}, {"(V)", 3, 0, false, false, false, false},
		{"1+2*3", 0, 7, false, true, true, true}, {"-1", 0, 1, true, true, true, true},
		{"2.0", 0, 2, false, true, false, true}, {"2.5", 0, 2, false, false, false, true},
		{"float64(3)", 0, 3, false, true, false, false}, {"uint64(7)", 0, 7, false, true, true, true},
		{"0x80000000", 0, 1 << 31, false, true, true, true},
		{"9223372036854775807", 0, math.MaxInt64, false, true, true, true},
		{"9223372036854775808", 0, 1 << 63, false, true, true, true},
	}
	for _, width := range []int{32, 64} {
		check, fs := newCheck(width)
		for _, e := range arrayEdges {
			emitArray(width, check, fs, e.expr, e.tag, e.n, e.neg, e.integral, e.intKind, e.eligible)
		}
	}
	litCheck, litFS := newCheck(64)
	kinds := []BasicKind{UntypedInt, UntypedFloat, UntypedComplex, UntypedRune, UntypedString}
	emitLiteral := func(tag int, text, want string) {
		t.Helper()
		e, ok := parse(litFS, text).(*ast.BasicLit)
		if !ok {
			t.Fatalf("not a literal: %q", text)
		}
		litCheck.firstErr = nil
		var x operand
		litCheck.basicLit(&x, e)
		if len(diagnostics) != 0 || x.mode() != constant_ || x.typ() != Typ[kinds[tag]] || x.expr != e {
			t.Fatalf("literal %q: got %v / %v", text, x, diagnostics)
		}
		var got string
		switch tag {
		case 0, 3:
			got = x.val.ExactString()
		case 1, 2:
			v := x.val
			if tag == 2 {
				if constant.Sign(constant.Real(v)) != 0 {
					t.Fatal("imaginary literal has nonzero real part")
				}
				v = constant.Imag(v)
			}
			got = constant.Num(v).ExactString() + "/" + constant.Denom(v).ExactString()
		case 4:
			got = fmt.Sprintf("%x", constant.StringVal(x.val))
		}
		if got != want {
			t.Fatalf("literal %q: got %q want %q", text, got, want)
		}
		fmt.Fprintf(rows, "1 %d", tag)
		for _, b := range []byte(text) {
			fmt.Fprintf(rows, " %d", b)
		}
		fmt.Fprintf(rows, "|%d:%s\n", tag, want)
	}
	for _, e := range []struct {
		tag        int
		text, want string
	}{
		{0, "0xff_ff", "65535"}, {0, "0o701", "449"}, {0, "0b1011", "11"}, {0, "18446744073709551615", "18446744073709551615"},
		{1, "0.5", "1/2"}, {1, "0x1.8p+2", "6/1"}, {2, "2.5i", "5/2"}, {2, "0i", "0/1"},
		{3, "'é'", "233"}, {3, "'\\n'", "10"}, {3, "'\\U0001F600'", "128512"},
		{4, `"x\x00é"`, "7800c3a9"}, {4, "`raw`", "726177"},
	} {
		emitLiteral(e.tag, e.text, e.want)
	}
	ops := []string{"+", "-", "*", "/", "%", "<"}
	emitBinary := func(op int, a, b int64) {
		t.Helper()
		text := fmt.Sprintf("%d %s %d", a, ops[op], b)
		e := parse(litFS, text).(*ast.BinaryExpr)
		litCheck.firstErr = nil
		var x operand
		litCheck.binary(&x, e, e.X, e.Y, e.Op, e.OpPos)
		offset := litFS.Position(e.Y.Pos()).Offset
		want := ""
		if (op == 3 || op == 4) && b == 0 {
			if x.isValid() || len(diagnostics) != 1 || diagnostics[0].go116code != DivByZero ||
				diagnostics[0].Msg != "invalid operation: division by zero" || litFS.Position(diagnostics[0].Pos).Offset != offset {
				t.Fatalf("binary %s: got %v / %v, want rhs division error", text, x, diagnostics)
			}
			want = fmt.Sprintf("zero:%d", offset)
		} else {
			if len(diagnostics) != 0 || x.mode() != constant_ {
				t.Fatalf("binary %s: got %v %v", text, x, diagnostics)
			}
			var n int64
			switch op {
			case 0:
				n = a + b
			case 1:
				n = a - b
			case 2:
				n = a * b
			case 3:
				n = a / b
			case 4:
				n = a % b
			case 5:
				n = int64(flag(a < b))
			}
			if op == 5 {
				if x.typ() != Typ[UntypedBool] || constant.BoolVal(x.val) != (n == 1) {
					t.Fatalf("comparison %s: got %v", text, x)
				}
			} else if x.typ() != Typ[UntypedInt] || x.val.ExactString() != strconv.FormatInt(n, 10) {
				t.Fatalf("binary %s: got %v want %d", text, x, n)
			}
			want = fmt.Sprintf("%t:%d", op == 5, n)
		}
		fmt.Fprintf(rows, "2 %d %d %d %d|%s\n", op, a, b, offset, want)
	}
	for op := range ops {
		for _, b := range []int64{0, 1, 7, 9} {
			emitBinary(op, 7, b)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		check32, files32 := newCheck(32)
		for i := range 17000 {
			n := rng.Uint64()
			if i%2 == 0 {
				n >>= 40
			}
			width := 64
			ac, fs := litCheck, litFS
			if i%3 == 0 {
				width, ac, fs = 32, check32, files32
			}
			emitArray(width, ac, fs, strconv.FormatUint(n, 10), 0, n, false, true, true, true)
			value := int64(rng.IntN(1 << 15))
			switch i % 5 {
			case 0:
				emitLiteral(0, fmt.Sprintf("0x%x", n), strconv.FormatUint(n, 10))
			case 1:
				emitLiteral(1, fmt.Sprintf("%d.5", value), fmt.Sprintf("%d/2", 2*value+1))
			case 2:
				emitLiteral(2, fmt.Sprintf("%d.5i", value), fmt.Sprintf("%d/2", 2*value+1))
			case 3:
				v := rune('a' + rng.IntN(26))
				emitLiteral(3, strconv.QuoteRune(v), fmt.Sprint(v))
			case 4:
				text := fmt.Sprintf("%d\x00é", value)
				emitLiteral(4, strconv.Quote(text), fmt.Sprintf("%x", text))
			}
			emitBinary(i%6, int64(rng.IntN(1024)), int64(rng.IntN(128)))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
