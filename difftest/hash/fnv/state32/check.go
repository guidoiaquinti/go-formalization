package main

import (
	"bytes"
	"encoding"
	"encoding/binary"
	"fmt"
	"hash"
	"hash/fnv"
	"log"
	"math"
	"math/rand/v2"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const offset = 2166136261

type variant struct {
	name  string
	make  func() hash.Hash32
	magic byte
}

var variants = [...]variant{
	{"FNV-1", fnv.New32, 1},
	{"FNV-1a", fnv.New32a, 2},
}

func (v variant) reference(initial uint32, data []byte) uint32 {
	const modulus = 1 << 32
	state := uint64(initial)
	for _, b := range data {
		if v.magic == 1 {
			state = (state*16777619)%modulus ^ uint64(b)
		} else {
			state = ((state ^ uint64(b)) * 16777619) % modulus
		}
	}
	return uint32(state)
}

type fixture struct {
	state uint32
	data  []byte
	split int
}

func (v variant) observe(c fixture) (string, error) {
	h, separate := v.make(), v.make()
	if h.Sum32() != offset || separate.Sum32() != offset || h == separate {
		return "", fmt.Errorf("constructor did not return distinct accumulators at the offset basis")
	}
	state := binary.BigEndian.AppendUint32([]byte{'f', 'n', 'v', v.magic}, c.state)
	if err := h.(encoding.BinaryUnmarshaler).UnmarshalBinary(state); err != nil {
		return "", fmt.Errorf("initialize arbitrary accumulator: %w", err)
	}
	if got := h.Sum32(); got != c.state || h.Sum32() != got {
		return "", fmt.Errorf("Sum32 from initial state: got %#x, want %#x", got, c.state)
	}
	data := bytes.Clone(c.data)
	result := fmt.Sprint(c.state)
	want := c.state
	for _, chunk := range [][]byte{data[:c.split], data[c.split:]} {
		want = v.reference(want, chunk)
		n, err := h.Write(chunk)
		got := h.Sum32()
		if n != len(chunk) || err != nil || got != want || h.Sum32() != got {
			return "", fmt.Errorf("Write(%x) returned (%d, %v) and state %#x, want (%d, nil) and %#x",
				chunk, n, err, got, len(chunk), want)
		}
		result += fmt.Sprintf(" %d %d true", got, n)
	}
	if separate.Sum32() != offset || !bytes.Equal(data, c.data) {
		return "", fmt.Errorf("writes changed separate instance or input")
	}
	if err := separate.(encoding.BinaryUnmarshaler).UnmarshalBinary(state); err != nil {
		return "", fmt.Errorf("initialize single-write accumulator: %w", err)
	}
	single := bytes.Clone(c.data)
	n, err := separate.Write(single)
	if got := separate.Sum32(); n != len(single) || err != nil || got != want || !bytes.Equal(single, c.data) {
		return "", fmt.Errorf("single Write returned (%d, %v) and state %#x, want (%d, nil) and %#x",
			n, err, got, len(single), want)
	}
	return result, nil
}

func run() error {
	var cases []fixture
	for _, state := range []uint32{0, 1, offset, math.MaxUint32} {
		cases = append(cases, fixture{state, nil, 0}, fixture{state, []byte{}, 0})
		for b := range 256 {
			cases = append(cases, fixture{state, []byte{byte(b)}, b % 2})
		}
		var ramp [256]byte
		for i := range ramp {
			ramp[i] = byte(i)
		}
		for _, split := range []int{0, 1, 128, 255, 256} {
			cases = append(cases, fixture{state, ramp[:], split})
		}
	}
	fixed := len(cases)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20_000 {
			data := make([]byte, random.IntN(49))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			cases = append(cases, fixture{random.Uint32(), data, random.IntN(len(data) + 1)})
		}
	}
	var wire bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&wire, c.state, " ", c.split)
		for _, b := range c.data {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	rows := check.LeanRows("godiff-fnv-state32", len(cases), &wire)
	for i, c := range cases {
		expected := fmt.Sprintf("%d %d", offset, offset)
		for _, v := range variants {
			got, err := v.observe(c)
			if err != nil {
				return fmt.Errorf("%s profile %d with initial state %#x and split %d: %w", v.name, i, c.state, c.split, err)
			}
			expected += " " + got
		}
		if rows[i] != expected {
			return fmt.Errorf("profile %d state %#x data %x split %d: Lean %q, want %q",
				i, c.state, c.data, c.split, rows[i], expected)
		}
	}
	fmt.Printf("%d 32-bit FNV state profiles matched per variant, including %d deterministic profiles and PCG seeds (17,0), (103,0), (2027,0)\n", len(cases), fixed)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
