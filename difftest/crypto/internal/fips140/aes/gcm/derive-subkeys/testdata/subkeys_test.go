package gcm

import (
	"crypto/internal/fips140/aes"
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanCMACDeriveSubkeys(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CMAC_SUBKEYS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key                     []byte
		Previous, First, Second [16]byte
		NewFirst, NewSecond     [16]byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51003 {
		t.Fatalf("read %d cases, want 51003", len(rows))
	}
	checkNilCMACInput(t, "NewCMAC", func() { NewCMAC(nil) })
	checkNilCMACInput(t, "NewCounterKDF", func() { NewCounterKDF(nil) })
	for i, row := range rows {
		block, err := aes.New(row.Key)
		if err != nil {
			t.Fatal(err)
		}
		state := CMAC{b: *block, k1: row.Previous, k2: [16]byte{0xff}}
		state.deriveSubkeys()
		if state.b != *block || state.k1 != row.First || state.k2 != row.Second {
			t.Fatalf("row %d: got subkeys %x and %x, want %x and %x",
				i, state.k1, state.k2, row.First, row.Second)
		}
		initial := *block
		first, second := NewCMAC(block), NewCMAC(block)
		if first == nil || second == nil || first == second || *block != initial {
			t.Fatalf("row %d: expected distinct constructors and unmodified input", i)
		}
		kdf, other := NewCounterKDF(block), NewCounterKDF(block)
		if kdf == nil || other == nil || kdf == other || *block != initial {
			t.Fatalf("row %d: expected distinct KDFs and unmodified input", i)
		}
		*block = aes.Block{}
		for _, created := range []*CMAC{first, second, &kdf.mac, &other.mac} {
			if created.b != initial || created.k1 != row.NewFirst || created.k2 != row.NewSecond {
				t.Fatalf("row %d: wrong constructed block or subkeys", i)
			}
		}
	}
}

func checkNilCMACInput(t *testing.T, name string, construct func()) {
	t.Helper()
	defer func() {
		if _, ok := recover().(runtime.Error); !ok {
			t.Errorf("%s(nil) did not panic with a runtime error", name)
		}
	}()
	construct()
}
