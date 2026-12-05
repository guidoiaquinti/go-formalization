package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	HasData bool
	Length  int
	Args    []uint64
	Want    int
}

func width(value uint64) int {
	return max(1, (bits.Len64(value)+6)/7)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(hasData bool, length int, args []uint64) {
		tc := testCase{HasData: hasData, Length: length, Args: args, Want: 1}
		flag := 0
		if hasData {
			flag = 1
			tc.Want += width(uint64(length)) + length
		}
		fmt.Fprintf(&input, "%d %d", flag, length)
		for _, arg := range args {
			fmt.Fprintf(&input, " %d", arg)
			tc.Want += width(arg)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for _, hasData := range []bool{false, true} {
		for _, length := range []int{0, 1, 127, 128, 129, 16383, 16384, 16385} {
			add(hasData, length, nil)
			add(hasData, length, []uint64{0, ^uint64(0)})
			for shift := 7; shift <= 63; shift += 7 {
				boundary := uint64(1) << shift
				add(hasData, length, []uint64{boundary - 1, boundary, boundary + 1})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			args := make([]uint64, random.IntN(9))
			for i := range args {
				args[i] = random.Uint64() >> random.IntN(64)
			}
			add(random.IntN(2) != 0, random.IntN(1025), args)
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-encoded-size", len(cases), &input) {
		if got != strconv.Itoa(cases[i].Want) {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	temp, err := os.MkdirTemp("", "golean-trace-encoded-size-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	path := filepath.Join(temp, "cases.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TRACE_ENCODED_SIZE_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/encoded-size/testdata/encoded_size_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanEncodedSize", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched the encoded size specification on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
