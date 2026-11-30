package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type lucasFixture struct {
	N, Want string
}

func TestGoLeanLucas(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_LUCAS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	stk := getStack()
	defer stk.free()

	decoder := gob.NewDecoder(file)
	count := 0
	for {
		var row lucasFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		count++
		n, ok := new(Int).SetString(row.N, 10)
		if !ok || n.Sign() < 0 {
			t.Fatalf("invalid natural number %q", row.N)
		}
		got := func() (observed string) {
			defer func() {
				if failure := recover(); failure != nil {
					message := fmt.Sprint(failure)
					switch {
					case message == "underflow":
						observed = message
					case strings.HasPrefix(message, "math/big: internal error: cannot find (D/n) = -1 for "):
						observed = "parameter limit"
					default:
						panic(failure)
					}
				}
			}()
			return strconv.FormatBool(n.abs.probablyPrimeLucas(stk))
		}()
		if got != row.Want || n.String() != row.N {
			t.Fatalf("row %+v: Go %s, operand %s", row, got, n)
		}
	}
	if count == 0 {
		t.Fatal("no Lucas fixtures")
	}
	t.Logf("compared %d Lucas fixtures", count)
}
