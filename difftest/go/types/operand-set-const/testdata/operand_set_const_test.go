package types

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func renderOperandConstant(v constant.Value) string {
	if v == nil {
		return "nil"
	}
	rational := func(x constant.Value) string {
		return constant.Num(x).ExactString() + "/" + constant.Denom(x).ExactString()
	}
	switch v.Kind() {
	case constant.Int:
		return "int:" + v.ExactString()
	case constant.Float:
		return "float:" + rational(v)
	case constant.Complex:
		if constant.Sign(constant.Real(v)) != 0 {
			panic("unexpected nonzero real component")
		}
		return "imag:" + rational(constant.Imag(v))
	case constant.String:
		s := constant.StringVal(v)
		fields := make([]string, len(s))
		for i := range len(s) {
			fields[i] = strconv.Itoa(int(s[i]))
		}
		return "string:" + strings.Join(fields, ",")
	default:
		panic("unexpected operand constant kind")
	}
}

func TestGoLeanOperandSetConst(t *testing.T) {
	tokens := []token.Token{token.INT, token.FLOAT, token.IMAG, token.CHAR, token.STRING, token.IDENT, token.ADD}
	previous := []constant.Value{nil, constant.MakeInt64(12345), constant.MakeString("old")}
	boundaries := [][]string{
		{"0", "-1", "0xff", "0b10", "1_000", "9223372036854775808", "0x", "08", "!"},
		{"0", "-0.0", "0.5", "1e2", "0x1.fp-2", "1e", "!", ""},
		{"0i", "-1i", "0.125i", "1e2i", "0x1p-1i", "i", "1"},
		{"'A'", "'界'", "'\\n'", "'\\x80'", "''", "'\\q'", ""},
		{"\"\"", "\"日本語\"", "\"line\\n\"", "`raw\rtext`", "\"\\xff\"", "\"\\q\"", ""},
		{"name"},
		{"+"},
	}
	var rows strings.Builder
	record := func(mode operandMode, initialType BasicKind, stale, tag int, literal string) {
		expr := ast.NewIdent("old")
		x := operand{mode_: mode, typ_: Typ[initialType], val: previous[stale], expr: expr, id: _Cap}
		panicked := false
		func() {
			defer func() {
				if failure := recover(); failure != nil {
					if failure != "unreachable" {
						panic(failure)
					}
					panicked = true
				}
			}()
			x.setConst(tokens[tag], literal)
		}()
		if x.expr != expr || x.id != _Cap {
			t.Fatal("setConst changed expression or builtin ID")
		}
		fmt.Fprintf(&rows, "%d %d %d %d", mode, initialType, stale, tag)
		for i := range len(literal) {
			fmt.Fprintf(&rows, " %d", literal[i])
		}
		if panicked {
			if x.mode_ != mode || x.typ_ != Typ[initialType] || x.val != previous[stale] {
				t.Fatal("unsupported token changed the operand before panicking")
			}
			fmt.Fprintln(&rows, "|panic")
			return
		}
		basic, ok := x.typ_.(*Basic)
		if !ok || x.typ_ != Typ[basic.kind] {
			t.Fatal("operand did not store the canonical basic type")
		}
		fmt.Fprintf(&rows, "|%d %d %s\n", x.mode_, basic.kind, renderOperandConstant(x.val))
	}
	modes := []operandMode{invalid, variable, value, constant_}
	for tag, literals := range boundaries {
		for _, literal := range literals {
			for _, mode := range modes {
				for stale := range previous {
					record(mode, Int, stale, tag, literal)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			tag := random.IntN(5)
			mode := modes[random.IntN(len(modes))]
			stale := random.IntN(len(previous))
			var literal string
			switch tag {
			case 0:
				literal = strconv.FormatInt(random.Int64(), 10)
			case 1, 2:
				literal = fmt.Sprintf("%d.%03d", random.IntN(1000)-500, random.IntN(1000))
				if tag == 2 {
					literal += "i"
				}
			case 3:
				literal = strconv.QuoteRune(rune(random.IntN(0x700)))
			case 4:
				raw := make([]byte, random.IntN(13))
				for j := range raw {
					raw[j] = byte(random.Uint64())
				}
				literal = strconv.Quote(string(raw))
			}
			if i%13 == 0 {
				literal = ""
			}
			record(mode, String, stale, tag, literal)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_OPERAND_SET_CONST_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
