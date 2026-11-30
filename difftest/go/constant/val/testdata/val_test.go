package constant

import (
	"encoding/gob"
	"fmt"
	"io"
	"math/big"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanConstantVal(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSTANT_VAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c struct {
			N            int64
			Split, Flags int
			Raw          []byte
			Want         string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned Val rows", row)
				return
			}
			t.Fatal(err)
		}
		var s *stringVal
		if c.Flags&1 == 0 {
			s = &stringVal{l: &stringVal{s: string(c.Raw[:c.Split])}, r: &stringVal{s: string(c.Raw[c.Split:])}}
		}
		i := new(big.Int).SetInt64(c.N)
		r := new(big.Rat).SetFrac64(c.N, 7)
		f := new(big.Float).SetInt64(c.N)
		if c.Flags&2 != 0 {
			i = nil
		}
		if c.Flags&4 != 0 {
			r = nil
		}
		if c.Flags&8 != 0 {
			f = nil
		}
		render := func(v Value) (result string) {
			defer func() {
				if value := recover(); value != nil {
					_, ok := value.(runtime.Error)
					if !ok || v != (*stringVal)(nil) {
						panic(value)
					}
					result = "panic"
				}
			}()
			switch got := Val(v).(type) {
			case bool:
				return fmt.Sprintf("bool:%t", got)
			case string:
				if s.l != nil || s.r != nil || s.s != got {
					t.Fatal("string tree was not flattened")
				}
				wire := make([]string, len(got))
				for j := range len(got) {
					wire[j] = strconv.Itoa(int(got[j]))
				}
				return "string:" + strings.Join(wire, ",")
			case int64:
				return fmt.Sprintf("int64:%d", got)
			case *big.Int:
				if got != i {
					t.Fatal("int pointer changed")
				}
				if got == nil {
					return "int:nil"
				}
				return "int:1"
			case *big.Rat:
				if got != r {
					t.Fatal("rat pointer changed")
				}
				if got == nil {
					return "rat:nil"
				}
				return "rat:2"
			case *big.Float:
				if got != f {
					t.Fatal("float pointer changed")
				}
				if got == nil {
					return "float:nil"
				}
				return "float:3"
			case nil:
				return "nil"
			default:
				t.Fatalf("unexpected result type %T", got)
				return ""
			}
		}
		values := []Value{boolVal(c.Flags&16 != 0), s, int64Val(c.N), intVal{i}, ratVal{r}, floatVal{f},
			complexVal{int64Val(1), int64Val(2)}, unknownVal{}, nil}
		out := make([]string, len(values))
		for j, v := range values {
			out[j] = render(v)
		}
		if actual := strings.Join(out, "|"); actual != c.Want {
			t.Fatalf("row %d %+v gave %q", row, c, actual)
		}
	}
}
