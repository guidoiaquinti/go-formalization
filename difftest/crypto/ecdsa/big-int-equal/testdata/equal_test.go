package ecdsa

import (
	"bufio"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func observeEquality(a, b *big.Int) (equal bool, raised any) {
	defer func() { raised = recover() }()
	return bigIntEqual(a, b), nil
}

func TestGoLeanBigIntEqual(t *testing.T) {
	dir := os.Getenv("GOLEAN_ECDSA_BIG_INT_EQUAL")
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
	record := func(profile int, a, b *big.Int) {
		t.Helper()
		fmt.Fprintln(wire, profile, a, b)
		left, right := new(big.Int).Set(a), new(big.Int).Set(b)
		if profile == 1 || profile == 3 {
			left = nil
		}
		if profile == 2 || profile == 3 {
			right = nil
		}
		got, raised := observeEquality(left, right)
		if profile != 0 {
			if _, ok := raised.(runtime.Error); !ok {
				t.Fatalf("profile %d: got panic %v, want runtime.Error", profile, raised)
			}
			fmt.Fprintln(expected, "panic")
			return
		}
		want := a.CmpAbs(b) == 0
		if raised != nil || got != want || left.Cmp(a) != 0 || right.Cmp(b) != 0 {
			t.Fatalf("%s / %s: got %t and panic %v, want %t and unchanged inputs", a, b, got, raised, want)
		}
		fmt.Fprintln(expected, want)
	}
	for i := int64(-64); i <= 64; i++ {
		for j := int64(-64); j <= 64; j++ {
			record(0, big.NewInt(i), big.NewInt(j))
		}
	}
	for profile := 1; profile <= 3; profile++ {
		record(profile, big.NewInt(0), big.NewInt(1))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var raw [64]byte
			random.Read(raw[:])
			a := new(big.Int).SetBytes(raw[:1+random.Intn(len(raw))])
			b := new(big.Int).Set(a)
			switch i % 4 {
			case 1:
				b.Neg(b)
			case 2:
				b.Xor(b, big.NewInt(1))
			case 3:
				b.SetBytes(raw[:])
			}
			if i%2 == 0 {
				a.Neg(a)
			}
			record(0, a, b)
		}
	}
	for _, writer := range []*bufio.Writer{wire, expected} {
		if err := writer.Flush(); err != nil {
			t.Fatal(err)
		}
	}
}
