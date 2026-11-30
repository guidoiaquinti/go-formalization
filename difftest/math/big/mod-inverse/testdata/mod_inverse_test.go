package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type modInverseFixture struct {
	Operation           int
	Base, Modulus, Want string
}

func inverseObservation(call func() string) (value string) {
	defer func() {
		if failure := recover(); failure != nil {
			switch message := fmt.Sprint(failure); {
			case strings.Contains(message, "division by zero"):
				value = "divide by zero"
			case strings.Contains(message, "nil pointer dereference"):
				value = "nil pointer"
			default:
				panic(failure)
			}
		}
	}()
	return call()
}

func TestGoLeanModInverse(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_MOD_INVERSE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	parse := func(s string) *Int {
		n, ok := new(Int).SetString(s, 10)
		if !ok {
			t.Fatalf("invalid integer %q", s)
		}
		return n
	}
	decoder := gob.NewDecoder(file)
	total := 0
	for {
		var row modInverseFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		total++
		base, modulus := parse(row.Base), parse(row.Modulus)
		observe := func(label string, call func() string) {
			t.Helper()
			if got := inverseObservation(call); got != row.Want {
				t.Fatalf("%s with base %s and modulus %s: Go %s; Lean %s", label, row.Base, row.Modulus, got, row.Want)
			}
		}
		switch row.Operation {
		case 0, 1:
			run := func(label string, z, g, n *Int) {
				observe(label, func() string {
					saved := ""
					if z != nil {
						saved = z.String()
					}
					result := z.ModInverse(g, n)
					if result == nil {
						if z != nil && z.String() != saved {
							t.Fatalf("failed inverse changed receiver from %s to %s", saved, z)
						}
						return "no inverse"
					}
					if result != z {
						t.Fatal("inverse returned a different receiver")
					}
					return result.String()
				})
			}
			if row.Operation == 1 {
				run("nil receiver", nil, base, modulus)
				break
			}
			run("disjoint receiver", NewInt(-17), base, modulus)
			baseAlias := new(Int).Set(base)
			run("receiver aliases base", baseAlias, baseAlias, modulus)
			modulusAlias := new(Int).Set(modulus)
			run("receiver aliases modulus", modulusAlias, base, modulusAlias)
		case 2:
			observe("nat wrapper", func() string {
				z := (nat(nil)).modInverse(base.abs, modulus.abs)
				return (&Int{abs: z}).String()
			})
		default:
			t.Fatalf("unknown operation %d", row.Operation)
		}
	}
	if total == 0 {
		t.Fatal("no modular inverse fixtures")
	}
	t.Logf("compared %d modular inverse fixtures", total)
}
