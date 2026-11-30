package syntax

import (
	"encoding/gob"
	"io"
	"os"
	"runtime"
	"strconv"
	"testing"
)

type classMatchFixture struct {
	Opcode int
	Query  rune
	Runes  []rune
	Want   string
}

func observeClassBool(f func() bool) (outcome string) {
	defer func() {
		if value := recover(); value != nil {
			if _, ok := value.(runtime.Error); !ok {
				panic(value)
			}
			outcome = "panic"
		}
	}()
	return strconv.FormatBool(f())
}

func TestGoLeanClassMatch(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SYNTAX_CLASS_MATCH"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c classMatchFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		var expr *Regexp
		if c.Opcode >= 0 {
			expr = &Regexp{Op: Op(c.Opcode), Rune: c.Runes}
		}
		class := observeClassBool(func() bool { return isCharClass(expr) })
		match := observeClassBool(func() bool { return matchRune(expr, c.Query) })
		if got := class + " " + match; got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}
