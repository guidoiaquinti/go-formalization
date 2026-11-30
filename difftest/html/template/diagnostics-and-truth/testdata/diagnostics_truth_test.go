package template

import (
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
	"text/template/parse"
	"unsafe"
)

type diagnosticFixture struct {
	Kind, Variant, Code, Line, Number, Node, Format   int
	Name, Prefix, Description, Suffix, TreeName, Want string
}

func truthInput(kind, variant int) any {
	nonzero := variant >= 2
	n := [8]int64{0, 0, 1, -1, 17, -17, 63, -127}[variant]
	unsigned := [8]uint64{0, 0, 1, 2, 15, 127, 128, 255}[variant]
	f := [8]float64{0, math.Copysign(0, -1), 1, -1, math.NaN(), math.Inf(1), math.Inf(-1), math.SmallestNonzeroFloat32}[variant]
	switch kind {
	case 0:
		return nil
	case 1:
		if nonzero {
			return [1]int{}
		}
		return [0]int{}
	case 2:
		if nonzero {
			return map[string]int{"value": 0}
		}
		if variant == 1 {
			return map[string]int{}
		}
		return (map[string]int)(nil)
	case 3:
		if nonzero {
			return []int{0}
		}
		if variant == 1 {
			return []int{}
		}
		return ([]int)(nil)
	case 4:
		if nonzero {
			return "\x00"
		}
		return ""
	case 5:
		return variant%2 != 0
	case 6:
		return complex(float32(f), 0)
	case 7:
		return complex(0, f)
	case 8:
		return float32(f)
	case 9:
		return f
	case 10:
		if nonzero {
			return make(chan int)
		}
		return (chan int)(nil)
	case 11:
		if nonzero {
			return func() {}
		}
		return (func())(nil)
	case 12:
		if nonzero {
			return new(int)
		}
		return (*int)(nil)
	case 13:
		if nonzero {
			return unsafe.Pointer(new(int))
		}
		return unsafe.Pointer(nil)
	case 14:
		return int(n)
	case 15:
		return int8(n)
	case 16:
		return int16(n)
	case 17:
		return int32(n)
	case 18:
		return n
	case 19:
		return uint(unsigned)
	case 20:
		return uint8(unsigned)
	case 21:
		return uint16(unsigned)
	case 22:
		return uint32(unsigned)
	case 23:
		return unsigned
	case 24:
		return uintptr(unsigned)
	default:
		return struct{}{}
	}
}

func encodeDiagnostic(s string) string {
	values := make([]string, 0, len(s))
	for i := range len(s) {
		values = append(values, strconv.Itoa(int(s[i])))
	}
	return strings.Join(values, ",")
}

func checkDiagnostic(t *testing.T, c diagnosticFixture) string {
	t.Helper()
	var node parse.Node
	if c.Node != 0 {
		expr := c.Prefix + "{{.Value}}"
		trees, err := parse.Parse(c.TreeName, expr, "", "")
		if err != nil {
			t.Fatal(err)
		}
		root := trees[c.TreeName].Root
		node = root.Nodes[len(root.Nodes)-1]
		if got, want := int(node.Position()), len(c.Prefix)+2; got != want {
			t.Fatalf("node position %d, want %d", got, want)
		}
	}
	code := ErrorCode(c.Code)
	input := (&Error{ErrorCode: code, Node: node, Name: c.Name, Line: c.Line, Description: c.Description}).Error()
	var result *Error
	switch c.Format {
	case 0:
		result = errorf(code, node, c.Line, "%s", c.Description)
	case 1:
		result = errorf(code, node, c.Line, "%s <%d> %% %s", c.Description, c.Number, c.Suffix)
	case 2:
		result = errorf(code, node, c.Line, "%d:%s%s", c.Number, c.Suffix, c.Description)
	default:
		result = errorf(code, node, c.Line, "%%%%%s", c.Suffix)
	}
	if result.Node != node {
		t.Fatal("errorf replaced the parse node")
	}
	value, ok := IsTrue(truthInput(c.Kind, c.Variant))
	return fmt.Sprintf("%s|%s|%d|%d|%s|%s|%t|%t", encodeDiagnostic(input), encodeDiagnostic(result.Error()),
		result.ErrorCode, result.Line, encodeDiagnostic(result.Name), encodeDiagnostic(result.Description), value, ok)
}

func TestGoLeanDiagnosticsAndTruth(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HTML_DIAGNOSTICS_TRUTH"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c diagnosticFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d diagnostic and truth observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := checkDiagnostic(t, c); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
	}
}
