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
	Fields byte
	Data   []byte
	Want   string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(fields byte, data []byte) {
		fmt.Fprint(&input, fields)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{Fields: fields, Data: data})
	}
	for exponent := range 8 {
		for _, version := range []string{"GIF87a", "GIF89a", "GIF88a", "GIX89a"} {
			fields := byte(128 + exponent)
			data := append([]byte(version), 255, 255, 1, 128, fields, 255, 99)
			data = append(data, bytes.Repeat([]byte{0xfc, 0xae, 0x04}, 1<<(1+exponent))...)
			for _, size := range []int{0, 5, 12, 13, len(data) - 1, len(data)} {
				add(fields, data[:size])
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			version := []string{"GIF87a", "GIF89a", "GIF88a", "BAD89a"}[random.IntN(4)]
			exponent := random.IntN(4)
			fields := byte(exponent)
			if random.IntN(2) == 0 {
				fields |= 128
			}
			data := append([]byte(version), byte(random.Uint32()), byte(random.Uint32()), byte(random.Uint32()), byte(random.Uint32()), fields, byte(random.Uint32()), byte(random.Uint32()))
			for range 3*(1<<(exponent+1)) + 2 {
				data = append(data, byte(random.Uint32()))
			}
			if random.IntN(2) == 0 {
				data = data[:random.IntN(len(data)+1)]
			}
			add(fields, data)
		}
	}
	for i, got := range check.LeanRows("godiff-gif-screen", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-gif-screen-*.json")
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
	if err := os.Setenv("GOLEAN_GIF_SCREEN_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/gif/screen/testdata/screen_test.go"
	if err := check.TestInPackage("image/gif", "TestGoLeanGIFScreen", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GIF screen, color table and format recognition on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
