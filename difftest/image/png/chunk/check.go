package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Failure, Prefailed, Length, SignatureSize, CorruptSignature, ChecksumSize, CorruptChecksum int
	Payload                                                                                    []byte
	Want                                                                                       string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d", tc.Failure, tc.Prefailed, tc.Length, tc.SignatureSize, tc.CorruptSignature, tc.ChecksumSize, tc.CorruptChecksum)
		for _, b := range tc.Payload {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for failure := range 5 {
		for size := range 10 {
			add(testCase{Failure: failure, SignatureSize: size, ChecksumSize: min(size, 5), Payload: []byte{0, 255, 'a'}})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{Failure: random.IntN(5), Length: random.IntN(2), SignatureSize: random.IntN(10),
				CorruptSignature: random.IntN(2), ChecksumSize: random.IntN(6), CorruptChecksum: random.IntN(2),
				Payload: make([]byte, random.IntN(33))}
			if random.IntN(10) == 0 {
				tc.Prefailed = 1
			}
			for j := range tc.Payload {
				tc.Payload[j] = byte(random.Uint32())
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-png-chunk", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-png-chunk-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_PNG_CHUNK_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/png/chunk/testdata/chunk_test.go"
	if err := check.TestInPackage("image/png", "TestGoLeanPNGChunk", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched PNG chunk framing, checksum and error checks on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
