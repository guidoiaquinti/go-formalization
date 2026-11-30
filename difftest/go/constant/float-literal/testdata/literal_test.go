package constant

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func renderLiteral(value Value) string {
	switch x := value.(type) {
	case nil:
		return "nil"
	case unknownVal:
		return "unknown"
	case int64Val:
		return fmt.Sprintf("small:%d", x)
	case intVal:
		return "wide:" + x.val.String()
	case ratVal:
		return "rat:" + x.val.String()
	case floatVal:
		return fmt.Sprintf("float:%s:%d", x.ExactString(), x.val.Prec())
	case complexVal:
		return "complex:" + renderLiteral(x.re) + ":" + renderLiteral(x.im)
	case *stringVal:
		s := StringVal(x)
		parts := make([]string, len(s))
		for i := range parts {
			parts[i] = strconv.Itoa(int(s[i]))
		}
		return "string:" + strings.Join(parts, ",")
	default:
		panic("unexpected result type")
	}
}

func observeLiteral(literal string, tag, zero int) (text string) {
	defer func() {
		if p := recover(); p != nil {
			text = fmt.Sprintf("panic:%v", p)
		}
	}()
	if tag == 0 {
		return renderLiteral(makeFloatFromLiteral(literal))
	}
	tokens := []token.Token{token.ILLEGAL, token.INT, token.FLOAT, token.IMAG, token.CHAR, token.STRING, token.IDENT}
	return renderLiteral(MakeFromLiteral(literal, tokens[tag], uint(zero)))
}

func TestGoLeanFloatLiteral(t *testing.T) {
	type row struct {
		Tag, Zero     int
		Literal, Want string
	}
	file, err := os.Open(os.Getenv("GOLEAN_CONSTANT_FLOAT_LITERAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	counts := [2]int{}
	for i := 0; ; i++ {
		var c row
		if err := decoder.Decode(&c); err == io.EOF {
			t.Logf("pinned makeFloatFromLiteral matched %d rows and MakeFromLiteral matched %d rows", counts[0], counts[1])
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if got := observeLiteral(c.Literal, c.Tag, c.Zero); got != c.Want {
			t.Fatalf("row %d tag %d %q: Go got %s, Lean got %s", i, c.Tag, c.Literal, got, c.Want)
		}
		if c.Tag == 0 {
			counts[0]++
		} else {
			counts[1]++
		}
	}
}
