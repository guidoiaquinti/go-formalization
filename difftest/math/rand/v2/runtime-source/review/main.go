package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/math/rand/v2/runtime-source/overlay"
)

type fixture struct {
	Seed  [4]uint64
	Count int
	Want  string
}

func describe(words []uint64, state []byte) string {
	wordFields := make([]string, len(words))
	for i, word := range words {
		wordFields[i] = strconv.FormatUint(word, 10)
	}
	stateFields := make([]string, len(state))
	for i, value := range state {
		stateFields[i] = strconv.Itoa(int(value))
	}
	return strings.Join(wordFields, ",") + "/" + strings.Join(stateFields, ",")
}

func main() {
	key := [32]byte([]byte("ABCDEFGHIJKLMNOPQRSTUVWXYZ123456"))
	probe := rand.NewChaCha8(key)
	if a, b := probe.Uint64(), probe.Uint64(); a != 0xb773b6063d4616a5 || b != 0x1160af22a66abc3c {
		log.Fatalf("unexpected public stream prefix %x %x", a, b)
	}
	file, err := os.CreateTemp("", "golean-runtime-source-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	var expected []string
	var rejected [3]int
	for _, seed := range [][32]byte{key, {0xff, 0, 1, 0, 0x80}} {
		var words [4]uint64
		for i := range words {
			words[i] = binary.LittleEndian.Uint64(seed[8*i:])
		}
		for _, count := range []int{0, 2, 32, 33, 123, 124, 125, 249} {
			native := rand.NewChaCha8(seed)
			draws := make([]uint64, count)
			for i := range draws {
				draws[i] = native.Uint64()
			}
			state, err := native.MarshalBinary()
			must(err)
			correct := describe(draws, state)
			want := correct + "|" + correct
			expected = append(expected, want)
			must(encoder.Encode(fixture{words, count, want}))
			fmt.Fprintln(&input, words[0], words[1], words[2], words[3], count)
			if count < 2 {
				continue
			}
			replay := rand.NewChaCha8(seed)
			start, err := replay.MarshalBinary()
			must(err)
			_ = replay.Uint64()
			shifted := make([]uint64, count)
			for i := range shifted {
				shifted[i] = replay.Uint64()
			}
			shiftedState, err := replay.MarshalBinary()
			must(err)
			duplicate := append([]uint64(nil), draws...)
			duplicate[1] = duplicate[0]
			for i, mutant := range []string{describe(shifted, shiftedState), describe(duplicate, state), describe(draws, start)} {
				if mutant != correct {
					rejected[i]++
				}
			}
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_RAND_RUNTIME_SOURCE", file.Name()))
	must(overlay.Replay())
	for i, got := range check.LeanRows("godiff-rand-v2-runtime-source", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("Lean differs on fixture %d", i)
		}
	}
	if rejected != [3]int{14, 14, 14} {
		log.Fatalf("unexpected mutation rejection counts %v", rejected)
	}
	fmt.Printf("%d runtime source fixtures passed. Shifted, duplicate and stale-state mutations rejected %v.\n", len(expected), rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
