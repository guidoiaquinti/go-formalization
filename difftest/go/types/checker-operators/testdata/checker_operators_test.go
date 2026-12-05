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

func TestGoLeanTypesCheckerOperators(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_OPERATORS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	var diagnostics []Error
	type fixture struct {
		checker *Checker
		fs      *token.FileSet
	}
	makeFixture := func(width int) fixture {
		fs := token.NewFileSet()
		pkg := NewPackage("probe/operators", "operators")
		file, err := parser.ParseFile(fs, "decls.go", "package operators; var V int", 0)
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
		return fixture{check, fs}
	}
	native32, native64 := makeFixture(32), makeFixture(64)
	checkerFor := func(width int) fixture {
		if width == 32 {
			return native32
		}
		return native64
	}
	parse := func(p fixture, text string) ast.Expr {
		t.Helper()
		expr, err := parser.ParseExprFrom(p.fs, "operand.go", text, 0)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		diagnostics = diagnostics[:0]
		p.checker.firstErr = nil
		return expr
	}
	flag := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	validate := func(p fixture, text string, code Code, offset int, reason string) {
		t.Helper()
		if code == 0 {
			if len(diagnostics) != 0 {
				t.Fatalf("%q unexpectedly reported %v", text, diagnostics)
			}
		} else if len(diagnostics) != 1 || diagnostics[0].go116code != code ||
			p.fs.Position(diagnostics[0].Pos).Offset != offset || !strings.Contains(diagnostics[0].Msg, reason) {
			t.Fatalf("%q diagnostic %v; want code %v containing %q at offset %d", text, diagnostics, code, reason, offset)
		}
	}
	checkConst := func(x operand, text, kind, want string) {
		t.Helper()
		expected := map[string]Type{"int": Typ[UntypedInt], "uint8": Typ[Uint8], "bool": Typ[UntypedBool], "index": Typ[Int], "uint64": Typ[Uint64]}
		actual := ""
		if x.mode() == constant_ {
			if x.val.Kind() == constant.Bool {
				actual = strconv.Itoa(flag(constant.BoolVal(x.val)))
			} else {
				actual = x.val.ExactString()
			}
		}
		if x.typ() != expected[kind] || actual != want {
			t.Fatalf("%q: got %v want %s %s", text, x, kind, want)
		}
	}
	unary := func(op int, n int64) {
		t.Helper()
		p := native64
		expression := []string{fmt.Sprintf("+%d", n), fmt.Sprintf("-%d", n), fmt.Sprintf("^%d", n),
			fmt.Sprintf("!%t", n != 0), fmt.Sprintf("^uint8(%d)", n), "!1", fmt.Sprintf("~%d", n), "&1", "&V"}[op]
		e := parse(p, expression).(*ast.UnaryExpr)
		var x operand
		p.checker.unary(&x, e)
		var expectedValue int64
		var code Code
		kind, category, reason := "int", "", ""
		offset := 0
		switch op {
		case 0:
			expectedValue = n
		case 1:
			expectedValue = -n
		case 2:
			expectedValue = ^n
		case 3:
			kind = "bool"
			expectedValue = int64(flag(n == 0))
		case 4:
			kind = "uint8"
			expectedValue = int64(^uint8(n))
		case 5:
			code, category, reason, offset = UndefinedOp, "undefined", "operator ! not defined", 1
		case 6:
			code, category, reason, expectedValue = UndefinedOp, "undefined", "cannot use ~", ^n
		case 7:
			code, category, reason, offset = UnaddressableOperand, "address", "cannot take address", 1
		case 8:
			kind = "*int"
		}
		validate(p, expression, code, offset, reason)
		want := fmt.Sprintf("%s:%d", kind, expectedValue)
		switch op {
		case 5, 7:
			if x.isValid() {
				t.Fatalf("unary %q kept an invalid result", expression)
			}
			want = fmt.Sprintf("%s@%d", category, offset)
		case 8:
			typ, ok := x.typ().(*Pointer)
			if x.mode() != value || !ok || typ.Elem() != Typ[Int] {
				t.Fatalf("address result %v", x)
			}
		default:
			checkConst(x, expression, kind, fmt.Sprint(expectedValue))
			if code != 0 {
				want += fmt.Sprintf(":%s@%d", category, offset)
			}
		}
		fmt.Fprintf(rows, "0 %d %d|%s\n", op, n, want)
	}
	shift := func(width, kind int, n int64, count int64, right bool) {
		t.Helper()
		p := checkerFor(width)
		left, rightText := fmt.Sprint(n), fmt.Sprint(count)
		if kind == 1 {
			left = "1.5"
		}
		if kind == 2 {
			rightText = "1.5"
			count = 1
		}
		symbol := "<<"
		if right {
			symbol = ">>"
		}
		text := left + " " + symbol + " " + rightText
		e := parse(p, text).(*ast.BinaryExpr)
		var x, y operand
		p.checker.expr(nil, &x, e.X)
		p.checker.expr(nil, &y, e.Y)
		p.checker.shift(&x, &y, e, e.Op)
		offset := len(left) + 4
		var code Code
		category, reason := "", ""
		switch {
		case kind == 1:
			code, category, reason = InvalidShiftOperand, "operand", "must be integer"
		case count < 0:
			code, category, reason = InvalidShiftCount, "count", "negative shift count"
		case kind == 2:
			code, category, reason = TruncatedFloat, "truncated", "truncated to uint"
		case width == 32 && count >= 1<<32:
			code, category, reason = NumericOverflow, "overflow", "overflows uint"
		case count > 1074:
			code, category, reason = InvalidShiftCount, "count", "invalid shift count"
		}
		want := ""
		if code == 0 {
			result := n << count
			if right {
				result = n >> count
			}
			checkConst(x, text, "int", fmt.Sprint(result))
			want = fmt.Sprintf("int:%d", result)
		} else {
			errorOffset := offset
			if kind == 1 {
				errorOffset = 0
			}
			validate(p, text, code, errorOffset, reason)
			if x.isValid() {
				t.Fatalf("shift %q kept valid result", text)
			}
			want = fmt.Sprintf("%s@%d", category, errorOffset)
		}
		if code == 0 {
			validate(p, text, 0, 0, "")
		}
		fmt.Fprintf(rows, "1 %d %d %d %d %d %d|%s\n", width, kind, n, count, flag(right), offset, want)
	}
	compare := func(op, kind int, a, b int64, switchCase bool) {
		t.Helper()
		p := native64
		left, right := fmt.Sprint(a), fmt.Sprint(b)
		if kind == 1 {
			left, right = fmt.Sprint(a != 0), fmt.Sprint(b != 0)
		}
		if kind == 2 {
			left, right = "int(1)", "uint(1)"
		}
		operators := []string{"==", "!=", "<", "<=", ">", ">="}
		text := left + " " + operators[op] + " " + right
		e := parse(p, text).(*ast.BinaryExpr)
		var x, y operand
		p.checker.expr(nil, &x, e.X)
		p.checker.expr(nil, &y, e.Y)
		p.checker.comparison(&x, &y, e.Op, switchCase)
		actual := op
		if switchCase {
			actual = 0
		}
		rhs := len(left) + len(operators[op]) + 2
		want := ""
		switch {
		case kind == 2:
			offset := rhs
			if switchCase {
				offset = 0
			}
			validate(p, text, MismatchedTypes, offset, "mismatched types")
			want = fmt.Sprintf("mismatch@%d", offset)
		case kind == 1 && actual > 1:
			validate(p, text, UndefinedOp, 0, "not defined")
			want = "undefined@0"
		default:
			validate(p, text, 0, 0, "")
			result := []bool{a == b, a != b, a < b, a <= b, a > b, a >= b}[actual]
			checkConst(x, text, "bool", strconv.Itoa(flag(result)))
			want = fmt.Sprintf("bool:%d", flag(result))
		}
		if (kind == 2 || kind == 1 && actual > 1) && x.isValid() {
			t.Fatalf("comparison %q kept valid result", text)
		}
		fmt.Fprintf(rows, "2 %d %d %d %d %d %d|%s\n", op, kind, a, b, flag(switchCase), rhs, want)
	}
	index := func(width, kind int, n int64, allowNegative bool) {
		t.Helper()
		p := checkerFor(width)
		text := fmt.Sprint(n)
		switch kind {
		case 1:
			text = fmt.Sprintf("int(%d)", n)
		case 2:
			text = fmt.Sprintf("uint64(%d)", n)
		case 3:
			text = "1.5"
		case 4:
			text = "float64(1)"
		}
		e := parse(p, text)
		var x operand
		p.checker.expr(nil, &x, e)
		ok := p.checker.isValidIndex(&x, InvalidIndex, "index", allowNegative)
		fits := width == 64 || n >= math.MinInt32 && n <= math.MaxInt32
		var code Code
		category, reason := "", ""
		switch {
		case kind == 3:
			code, category, reason = TruncatedFloat, "truncated", "truncated to int"
		case kind == 4:
			code, category, reason = InvalidIndex, "integer", "must be integer"
		case kind == 0 && !fits:
			code, category, reason = NumericOverflow, "overflow", "overflows int"
		case n < 0 && !allowNegative:
			code, category, reason = InvalidIndex, "negative", "must not be negative"
		case !fits:
			code, category, reason = InvalidIndex, "overflows-int", "overflows int"
		}
		validate(p, text, code, 0, reason)
		if ok != (code == 0) {
			t.Fatalf("index %s returned %t", text, ok)
		}
		want := category + "@0"
		if ok {
			expected, wire := "index", "int"
			if kind == 2 {
				expected, wire = "uint64", "uint64"
			}
			checkConst(x, text, expected, fmt.Sprint(n))
			want = fmt.Sprintf("%s:%d", wire, n)
		}
		fmt.Fprintf(rows, "3 %d %d %d %d|%s\n", width, kind, n, flag(allowNegative), want)
	}
	for op := range 9 {
		for _, n := range []int64{0, 1, 255} {
			unary(op, n)
		}
	}
	for _, width := range []int{32, 64} {
		for _, right := range []bool{false, true} {
			for _, n := range []int64{-1, 0, 7, 1075, 1 << 32} {
				shift(width, 0, 7, n, right)
			}
			shift(width, 1, 7, 1, right)
			shift(width, 2, 7, 1, right)
		}
		for _, allow := range []bool{false, true} {
			for _, n := range []int64{-1, 0, 1, math.MaxInt32, int64(math.MaxInt32) + 1} {
				index(width, 0, n, allow)
			}
			index(width, 1, -1, allow)
			index(width, 2, int64(math.MaxInt32)+1, allow)
			index(width, 3, 1, allow)
			index(width, 4, 1, allow)
		}
	}
	for op := range 6 {
		for _, force := range []bool{false, true} {
			for kind := range 3 {
				compare(op, kind, 1, 0, force)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			op := rng.IntN(9)
			n := rng.Int64N(1 << 15)
			if op == 3 {
				n %= 2
			}
			if op == 4 {
				n %= 256
			}
			unary(op, n)
			width := 32
			if i%2 == 0 {
				width = 64
			}
			shift(width, i%3, rng.Int64N(1<<16), rng.Int64N(40)-4, i%2 == 0)
			kind := rng.IntN(3)
			a, b := rng.Int64N(1<<15), rng.Int64N(1<<15)
			if kind == 1 {
				a, b = a%2, b%2
			}
			compare(rng.IntN(6), kind, a, b, i%5 == 0)
			kind = rng.IntN(5)
			n = rng.Int64N(1<<34) - (1 << 33)
			if kind == 1 {
				n = int64(int32(n))
			}
			if kind == 2 && n < 0 {
				n = -n
			}
			index(width, kind, n, i%3 == 0)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
