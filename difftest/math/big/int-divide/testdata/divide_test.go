package big

import (
	"encoding/gob"
	"io"
	"os"
	"testing"
)

func TestGoLeanIntDivide(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INT_DIVIDE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	parse := func(s string) *Int {
		n, ok := new(Int).SetString(s, 10)
		if !ok {
			t.Fatal(s)
		}
		return n
	}
	text := func(n *Int) string {
		if n == nil {
			return "nil"
		}
		return n.String()
	}
	for row := 0; ; row++ {
		var c struct {
			X, Y       string
			Mode, Z, R int
			Want       string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned Int.Divide rows", row)
				return
			}
			t.Fatal(err)
		}
		x, y := parse(c.X), parse(c.Y)
		shared := NewInt(-11)
		slot := func(which int) *Int {
			switch which {
			case 0:
				return nil
			case 1:
				return NewInt(27)
			case 2:
				return x
			case 3:
				return y
			default:
				return shared
			}
		}
		z, r := slot(c.Z), slot(c.R)
		divide := func() (observation string) {
			defer func() {
				if e := recover(); e != nil {
					message, ok := e.(string)
					if !ok || (message != "division by zero" && message != "unsupported rounding mode" && message != "underflow") {
						panic(e)
					}
					observation = "panic:" + message
				}
			}()
			q, m := z.Divide(x, y, r, RoundingMode(c.Mode))
			if q != z || m != r {
				t.Fatal("returned destination changed identity")
			}
			if (z != x && r != x && x.String() != c.X) || (z != y && r != y && y.String() != c.Y) {
				t.Fatal("untargeted operand changed")
			}
			return text(q) + ":" + text(m)
		}
		if got := divide(); got != c.Want {
			t.Fatalf("row %d %+v gave %s", row, c, got)
		}
	}
}
