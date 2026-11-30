package big

import (
	"encoding/gob"
	"io"
	"os"
	"testing"
)

type natExponentFixture struct {
	Operation                     int
	Base, Exponent, Modulus, Want string
}

func TestGoLeanNatExponent(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_BIG_NAT_EXPONENT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	stk := getStack()
	defer stk.free()

	parse := func(s string) nat {
		value, ok := new(Int).SetString(s, 10)
		if !ok || value.Sign() < 0 {
			t.Fatalf("invalid natural number %q", s)
		}
		return value.abs
	}
	decoder := gob.NewDecoder(f)
	total := 0
	for {
		var row natExponentFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		total++
		x, y, m := parse(row.Base), parse(row.Exponent), parse(row.Modulus)
		check := func(label string, got nat) {
			t.Helper()
			if value := (&Int{abs: got}).String(); value != row.Want {
				t.Fatalf("%s: %s ** %s mod %s = %s; Lean %s", label, row.Base, row.Exponent, row.Modulus, value, row.Want)
			}
		}
		switch row.Operation {
		case 0:
			check("expNN", nat(nil).expNN(nil, x, y, m, false))
			check("expNN slow", nat(nil).expNN(stk, x, y, m, true))
			baseAlias := nat(nil).set(x)
			check("expNN receiver aliases base", baseAlias.expNN(stk, baseAlias, y, m, false))
			alias := nat(nil).set(y)
			check("expNN receiver aliases exponent", alias.expNN(stk, x, alias, m, true))
		case 1:
			check("expNNMontgomery", nat(nil).expNNMontgomery(stk, x, y, m))
		case 2:
			check("expNNMontgomeryEven", nat(nil).expNNMontgomeryEven(stk, x, y, m))
		default:
			t.Fatalf("unknown operation %d", row.Operation)
		}
	}
	if total == 0 {
		t.Fatal("no natural exponent fixtures")
	}
	t.Logf("compared %d natural exponent fixtures", total)
}
