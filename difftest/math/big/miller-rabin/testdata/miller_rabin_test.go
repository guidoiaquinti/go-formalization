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

type millerRabinFixture struct {
	N, Want     string
	Repetitions int
	ForceTwo    bool
	Public      bool
}

func TestGoLeanMillerRabin(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_MILLER_RABIN"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	stk := getStack()
	defer stk.free()

	decoder := gob.NewDecoder(file)
	count := 0
	for {
		var row millerRabinFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		count++
		n, ok := new(Int).SetString(row.N, 10)
		if !ok || !row.Public && n.Sign() < 0 {
			t.Fatalf("invalid natural number %q", row.N)
		}
		got := func() (observed string) {
			defer func() {
				if failure := recover(); failure != nil {
					message := fmt.Sprint(failure)
					switch {
					case message == "negative n for ProbablyPrime":
						observed = "negative repetitions"
					case message == "underflow":
						observed = message
					case strings.Contains(message, "index out of range [-1]"):
						observed = "empty limit"
					default:
						panic(failure)
					}
				}
			}()
			if row.Public {
				return strconv.FormatBool(n.ProbablyPrime(row.Repetitions))
			}
			return strconv.FormatBool(n.abs.probablyPrimeMillerRabin(stk, row.Repetitions, row.ForceTwo))
		}()
		if got != row.Want || n.String() != row.N {
			t.Fatalf("row %+v: Go %s, operand %s", row, got, n)
		}
	}
	if count == 0 {
		t.Fatal("no Miller–Rabin fixtures")
	}
	t.Logf("compared %d Miller–Rabin fixtures", count)
}
