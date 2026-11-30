package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const target = "godiff-rand-v2-ziggurat"

type fixture struct {
	Table bool
	Words []uint64
	Want  string
}

func nativeProfile() int {
	switch runtime.GOARCH {
	case "arm64":
		return 2
	case "amd64":
		dir, err := os.MkdirTemp("", "golean-ziggurat-exp-")
		must(err)
		defer os.RemoveAll(dir)
		path := filepath.Join(dir, "profile")
		must(os.Setenv("GOLEAN_MATH_EXP_PROFILE", path))
		const fixtures = "difftest/math/exp/testdata/"
		must(check.TestInPackage("math", "TestGoLeanExpProfile",
			fixtures+"profile_amd64_test.go", fixtures+"observe_profile_amd64_test.go"))
		raw, err := os.ReadFile(path)
		must(err)
		fused, err := strconv.ParseBool(string(raw))
		must(err)
		if fused {
			return 1
		}
		return 0
	default:
		log.Fatalf("unmodeled architecture %s", runtime.GOARCH)
		return 0
	}
}

func main() {
	profile := nativeProfile()
	file, err := os.CreateTemp("", "golean-ziggurat-*.gob")
	must(err)
	defer os.Remove(file.Name())
	buffer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(buffer)
	table := check.LeanRows(target, 1, strings.NewReader("0 0\n"))[0]
	must(encoder.Encode(fixture{Table: true, Want: table}))
	compare := func(label string, rows [][]uint64) {
		var input bytes.Buffer
		for _, words := range rows {
			fmt.Fprint(&input, "1 ", profile)
			for _, word := range words {
				fmt.Fprint(&input, " ", word)
			}
			fmt.Fprintln(&input)
		}
		for i, modeled := range check.LeanRows(target, len(rows), &input) {
			must(encoder.Encode(fixture{Words: rows[i], Want: modeled}))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	edges := [][]uint64{nil}
	for strip := range 256 {
		for _, magnitude := range []uint64{0, 1, (1 << 31) - 1, 1 << 31, (1 << 32) - 1} {
			word := uint64(strip)<<32 | magnitude
			edges = append(edges, []uint64{word}, []uint64{word, 0, 0, 0},
				[]uint64{word, (1 << 53) - 1, (1 << 53) - 1, 0},
				[]uint64{word, 1, (1 << 53) - 1, 1 << 52, 1 << 52, 0})
		}
	}
	compare("boundaries", edges)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([][]uint64, 5000)
			for i := range rows {
				words := make([]uint64, 1+rng.Intn(7))
				for j := range words {
					words[j] = rng.Uint64()
				}
				if i%5 == 0 {
					// Strip zero plus a rejected fast-path magnitude drives the tail.
					words[0] = (words[0] &^ (255 << 32)) | (0xf0 << 24)
				}
				if i%7 == 0 {
					// Strip one has a zero integer cutoff in both samplers.
					words[0] = (words[0] &^ (255 << 32)) | (1 << 32)
				}
				rows[i] = words
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buffer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIGGURAT", file.Name()))
	must(check.TestInPackage("math/rand/v2", "TestGoLeanZiggurat",
		"difftest/math/rand/v2/ziggurat/testdata/ziggurat_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
