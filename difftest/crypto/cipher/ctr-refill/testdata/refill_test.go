package cipher

import (
	"bufio"
	"bytes"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

type refillCipher struct {
	Block
	width, queries, calls int
}

func (b *refillCipher) BlockSize() int {
	b.queries++
	return b.width
}

func (b *refillCipher) Encrypt(dst, src []byte) {
	b.calls++
	copy(dst[:b.width], src)
}

func TestGoLeanCTRRefill(t *testing.T) {
	dir := os.Getenv("GOLEAN_CTR_REFILL")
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
	number := func(data []byte) *big.Int { return new(big.Int).SetBytes(data) }
	record := func(capacity, used int, initial, counter []byte) {
		t.Helper()
		width := len(counter)
		backing := make([]byte, capacity)
		copy(backing, initial)
		block := &refillCipher{width: width}
		state := ctr{b: block, ctr: bytes.Clone(counter), out: backing[:len(initial)], outUsed: used}
		want := bytes.Clone(initial[used:])
		value := number(counter)
		modulus := new(big.Int).Lsh(big.NewInt(1), uint(width*8))
		for len(want)+width <= capacity {
			want = append(want, value.FillBytes(make([]byte, width))...)
			value.Add(value, big.NewInt(1)).Mod(value, modulus)
		}
		fmt.Fprintln(wire, capacity, used, len(initial), number(initial), width, number(counter))
		state.refill()
		if !bytes.Equal(state.out, want) || number(state.ctr).Cmp(value) != 0 ||
			state.outUsed != 0 || block.queries != 1 || block.calls != (len(want)-len(initial[used:]))/width {
			t.Fatalf("capacity %d used %d initial %x counter %x: got %x %x at %d", capacity, used, initial, counter, state.out, state.ctr, state.outUsed)
		}
		fmt.Fprintln(expected, len(want), number(want), value, 0)
	}
	record(0, 0, nil, []byte{0xff})
	record(1, 0, nil, []byte{0xff})
	record(7, 1, []byte{1, 2, 3}, []byte{0xff, 0xff})
	record(6, 0, []byte{1, 2, 3, 4, 5}, []byte{0, 0xfe})
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			capacity := random.Intn(65)
			initial := make([]byte, random.Intn(capacity+1))
			counter := make([]byte, 1+random.Intn(16))
			random.Read(initial)
			random.Read(counter)
			record(capacity, random.Intn(len(initial)+1), initial, counter)
		}
	}
	if err := wire.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := expected.Flush(); err != nil {
		t.Fatal(err)
	}
}
