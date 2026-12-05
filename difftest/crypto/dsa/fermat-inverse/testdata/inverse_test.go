package dsa

import (
	"bufio"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestGoLeanFermatInverse(t *testing.T) {
	dir := os.Getenv("GOLEAN_FERMAT_INVERSE")
	input, err := os.Create(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.Create(filepath.Join(dir, "output"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	wire, expected := bufio.NewWriter(input), bufio.NewWriter(output)
	record := func(k, p, want *big.Int) {
		t.Helper()
		base, modulus := new(big.Int).Set(k), new(big.Int).Set(p)
		got := fermatInverse(base, modulus)
		if got == nil || got.Cmp(want) != 0 || got == base || got == modulus ||
			base.Cmp(k) != 0 || modulus.Cmp(p) != 0 {
			t.Fatalf("base %s modulus %s: got %v, want %s and preserved inputs", k, p, got, want)
		}
		fmt.Fprintln(wire, k, p)
		fmt.Fprintln(expected, want)
	}
	for p := int64(2); p <= 129; p++ {
		for k := int64(-64); k <= 64; k++ {
			// Small moduli permit a direct repeated-product oracle.
			value := int64(1)
			for range p - 2 {
				value = (value*k%p + p) % p
			}
			record(big.NewInt(k), big.NewInt(p), big.NewInt(value))
		}
	}
	primes := []*big.Int{big.NewInt(257), big.NewInt(65537),
		new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 127), big.NewInt(1))}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var raw [32]byte
			random.Read(raw[:])
			p := primes[i%len(primes)]
			k := new(big.Int).SetBytes(raw[:])
			if i%2 == 1 {
				k.Neg(k)
			}
			want := new(big.Int).ModInverse(k, p)
			if want == nil {
				want = new(big.Int)
			}
			record(k, p, want)
		}
	}
	for _, writer := range []*bufio.Writer{wire, expected} {
		if err := writer.Flush(); err != nil {
			t.Fatal(err)
		}
	}
}
