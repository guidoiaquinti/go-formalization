package constant

import (
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanConstantMake(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSTANT_MAKE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c struct {
			Tag  int
			N, D string
			Raw  []byte
			Want string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned constructor rows", row)
				return
			}
			t.Fatal(err)
		}
		n, ok := new(big.Int).SetString(c.N, 10)
		if !ok {
			t.Fatal(c.N)
		}
		d, ok := new(big.Int).SetString(c.D, 10)
		if !ok {
			t.Fatal(c.D)
		}
		var input any
		var originalRat *big.Rat
		var originalFloat *big.Float
		switch c.Tag {
		case 0:
			input = n.Sign() != 0
		case 1:
			input = string(c.Raw)
		case 2:
			input = n.Int64()
		case 3:
			input = n
		case 4:
			originalRat = new(big.Rat).SetFrac(n, d)
			input = originalRat
		case 5:
			originalFloat = new(big.Float).SetPrec(93).SetRat(new(big.Rat).SetFrac(n, d))
			input = originalFloat
		case 6:
			input = new(big.Float).SetInf(n.Sign() < 0)
		case 7:
			input = (*big.Int)(nil)
		case 8:
			input = (*big.Rat)(nil)
		case 9:
			input = (*big.Float)(nil)
		case 11:
			originalFloat = new(big.Float).SetFloat64(math.Copysign(0, -1))
			input = originalFloat
		default:
			input = uint64(n.Int64())
		}
		render := func(v Value) string {
			switch result := v.(type) {
			case unknownVal:
				return "unknown"
			case boolVal:
				return fmt.Sprint("bool:", bool(result))
			case *stringVal:
				b := []byte(result.string())
				parts := make([]string, len(b))
				for i, byteValue := range b {
					parts[i] = strconv.Itoa(int(byteValue))
				}
				return "string:" + strings.Join(parts, ",")
			case int64Val:
				return "small:" + result.ExactString()
			case intVal:
				return fmt.Sprintf("large:%s:%t", result.val, result.val == n)
			case ratVal:
				if result.val != originalRat {
					t.Fatal("rational backing pointer changed")
				}
				return "rat:" + result.val.String()
			case floatVal:
				r, acc := result.val.Rat(nil)
				if acc != big.Exact {
					t.Fatal("unexpected rounded observation")
				}
				if c.Tag == 4 && result.val.Prec() != 512 {
					t.Fatal("rational fallback precision was not 512")
				}
				if r.Sign() == 0 && result.val.Signbit() {
					t.Fatal("zero was not canonicalized")
				}
				return fmt.Sprintf("float:%s:%t", r, result.val == originalFloat)
			default:
				t.Fatalf("unexpected result %T", v)
				return ""
			}
		}
		call := func() (result string) {
			defer func() {
				if e := recover(); e != nil {
					if _, ok := e.(runtime.Error); !ok || c.Tag < 7 || c.Tag > 9 {
						panic(e)
					}
					result = "panic"
				}
			}()
			return render(Make(input))
		}
		actual := call() + "|"
		if c.Tag == 4 {
			actual += render(makeRat(originalRat))
		} else {
			actual += "-"
		}
		if actual != c.Want {
			t.Fatalf("row %d %+v gave %q", row, c, actual)
		}
	}
}
