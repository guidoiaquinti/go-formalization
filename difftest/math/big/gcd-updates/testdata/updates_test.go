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

type gcdUpdateFixture struct {
	Operation                  int
	Mode                       bool
	A, B, U0, U1, V0, V1, Want string
}

func TestGoLeanGCDUpdates(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_GCD_UPDATES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	parseInt := func(s string) *Int {
		n, ok := new(Int).SetString(s, 10)
		if !ok {
			t.Fatalf("invalid integer %s", s)
		}
		return n
	}
	parseWord := func(s string) Word {
		n, err := strconv.ParseUint(s, 10, _W)
		if err != nil {
			t.Fatal(err)
		}
		return Word(n)
	}
	decoder := gob.NewDecoder(file)
	count := 0
	for {
		var row gcdUpdateFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		count++
		a, b := parseInt(row.A), parseInt(row.B)
		q, r := NewInt(-17), NewInt(31)
		var got string
		switch row.Operation {
		case 0:
			ua, ub := parseInt(row.U0), parseInt(row.U1)
			got = func() (value string) {
				defer func() {
					if failure := recover(); failure != nil {
						if !strings.Contains(fmt.Sprint(failure), "division by zero") {
							panic(failure)
						}
						value = "divide by zero"
					}
				}()
				na, nb, nr, nua, nub := euclidUpdate(a, b, ua, ub, q, r, row.Mode)
				if row.Mode {
					ua, ub = ub, ua
				}
				if na != b || nb != r || nr != a || nua != ua || nub != ub {
					t.Fatal("Euclidean update did not reuse the expected pointers")
				}
				return fmt.Sprintf("%s|%s|%s|%s|%s|%s", na, nb, nr, nua, nub, q)
			}()
		case 1:
			lehmerUpdate(a, b, q, r, parseWord(row.U0), parseWord(row.U1), parseWord(row.V0), parseWord(row.V1), row.Mode)
			// Normalize the display while retaining the raw sign as a separate observation.
			qValue, rValue := new(Int).Set(q), new(Int).Set(r)
			qValue.neg = qValue.neg && len(qValue.abs) > 0
			rValue.neg = rValue.neg && len(rValue.abs) > 0
			got = fmt.Sprintf("%s|%s|%s|%s|%t|%t", a, b, qValue, rValue, q.neg, r.neg)
		default:
			t.Fatalf("unknown GCD update operation %d", row.Operation)
		}
		if got != row.Want {
			t.Fatalf("%+v: Go %q; Lean %q", row, got, row.Want)
		}
	}
	if count == 0 {
		t.Fatal("no GCD update fixtures")
	}
	t.Logf("compared %d GCD update fixtures", count)
}
