package constant

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type componentFixture struct {
	A, B int
	X, Y int64
	Want string
}

func TestGoLeanComplexComponents(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPLEX_COMPONENT_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for row := 0; ; row++ {
		var input componentFixture
		if err := dec.Decode(&input); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned complex-component rows", row)
				return
			}
			t.Fatal(err)
		}
		names := map[Value]string{int64Val(0): "1:0"}
		a := componentInput(input.A, input.X, names)
		b := componentInput(input.B, input.Y, names)
		call := func(f func() Value) (out string) {
			defer func() {
				if recover() != nil {
					out = "panic"
				}
			}()
			return renderComponent(f(), names)
		}
		got := strings.Join([]string{
			fmt.Sprint(ord(a)), call(func() Value { return makeComplex(a, b) }),
			call(func() Value { return MakeImag(a) }), call(func() Value { return Real(a) }),
			call(func() Value { return Imag(a) }), call(func() Value { return ToComplex(a) }),
		}, "|")
		if got != input.Want {
			t.Fatalf("row %d (%+v): got %q", row, input, got)
		}
	}
}

func componentInput(tag int, id int64, names map[Value]string) Value {
	var out Value
	switch tag {
	case 0:
		return unknownVal{}
	case 1:
		out = int64Val(id)
	case 2:
		out = intVal{newInt().Lsh(newInt().SetInt64(id), 64)}
	case 3:
		out = ratVal{newRat().SetFrac64(id, 3)}
	case 4:
		out = floatVal{newFloat().SetInt64(id)}
	case 5:
		return complexVal{componentInput(2, id, names),
			complexVal{componentInput(3, id, names), componentInput(4, id, names)}}
	case 6:
		out = boolVal(id > 0)
	case 7:
		out = &stringVal{s: fmt.Sprint(id)}
	case 8:
		return nil
	case 9:
		return (*stringVal)(nil)
	}
	names[out] = fmt.Sprintf("%d:%d", tag, id)
	return out
}

func renderComponent(v Value, names map[Value]string) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case unknownVal:
		return "u"
	case complexVal:
		return "(" + renderComponent(x.re, names) + "," + renderComponent(x.im, names) + ")"
	case *stringVal:
		if x == nil {
			return "typedNilString"
		}
	}
	if name, ok := names[v]; ok {
		return name
	}
	return fmt.Sprintf("unexpected:%T", v)
}
