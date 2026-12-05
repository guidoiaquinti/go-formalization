package parse

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func numberRenderObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func numberRenderWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanNumberRender(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_NUMBER_RENDER"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present, hasBuilder int, initial, spelling string, variant int) {
		t.Helper()
		var node *NumberNode
		if present != 0 {
			node = &NumberNode{NodeType: NodeType(variant), Pos: Pos(variant), Text: spelling,
				IsInt: variant&1 != 0, IsUint: variant&2 != 0, IsFloat: variant&4 != 0, IsComplex: variant&8 != 0,
				Int64: int64(variant), Uint64: uint64(variant), Float64: float64(variant) * 0.125,
				Complex128: complex(float64(variant), -3)}
		}
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = new(strings.Builder)
			builder.WriteString(initial)
		}
		text, textPanic := numberRenderObserve(node.String)
		_, writePanic := numberRenderObserve(func() struct{} {
			node.writeTo(builder)
			return struct{}{}
		})
		if textPanic != (node == nil) || node != nil && text != spelling {
			t.Fatalf("String on %q: panic=%t text=%q", spelling, textPanic, text)
		}
		if writePanic != (node == nil || builder == nil) {
			t.Fatalf("writeTo on %q: panic=%t", spelling, writePanic)
		}
		if builder != nil {
			want := initial
			if node != nil {
				want += spelling
			}
			if got := builder.String(); got != want {
				t.Fatalf("writeTo on %q: got %q, want %q", spelling, got, want)
			}
		}

		fmt.Fprintf(out, "%d %d %d", present, hasBuilder, len(initial))
		for _, raw := range []string{initial, spelling} {
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
			}
		}
		if textPanic {
			fmt.Fprint(out, "@panic")
		} else {
			fmt.Fprint(out, "@", numberRenderWire(text))
		}
		if writePanic {
			fmt.Fprint(out, "~panic:")
		} else {
			fmt.Fprint(out, "~ok:")
		}
		if builder == nil {
			fmt.Fprintln(out, "nil")
		} else {
			fmt.Fprintln(out, numberRenderWire(builder.String()))
		}
	}

	for present := range 2 {
		for builder := range 2 {
			for i, spelling := range []string{"", "+0007", "0x1_ff", "1.25e+003", "-1+2i", "\xff\x00"} {
				emit(present, builder, "pre\x00", spelling, i)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			data := make([]byte, random.IntN(21))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			return string(data)
		}
		for range 17_000 {
			emit(random.IntN(2), random.IntN(2), raw(), raw(), int(random.Uint64()))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
