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
	Data        []byte
	Transparent int
	Want        string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(data []byte, transparent int) {
		fmt.Fprint(&input, transparent)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{Data: data, Transparent: transparent})
	}
	loopHeader := append([]byte{255, 11}, []byte("NETSCAPE2.0")...)
	loop := append(bytes.Clone(loopHeader), 3, 1, 255, 255, 0, 66)
	for i := 0; i <= len(loop); i++ {
		add(loop[:i], i%2)
	}
	for _, data := range [][]byte{{0}, {3, 0, 0, 0}, {249, 4, 0, 1, 2, 3, 44}, {249, 4, 1, 1, 2, 3, 0},
		{254, 0}, {255, 10, 1, 2, 3}, {1, 12, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		append(bytes.Clone(loopHeader), 0), append(bytes.Clone(loopHeader), 3, 2, 1, 2, 1, 8, 0)} {
		add(data, 0)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var data []byte
			switch random.IntN(7) {
			case 0:
				data = []byte{4, byte(random.Uint32()), byte(random.Uint32()), byte(random.Uint32()), byte(random.Uint32()), byte(random.IntN(2))}
			case 1:
				data = []byte{249, byte(3 + random.IntN(2)), byte(random.Uint32()), byte(random.Uint32()), byte(random.Uint32()), byte(random.Uint32()), byte(random.IntN(2))}
			case 2:
				data = append(bytes.Clone(loopHeader), 3, byte(random.IntN(3)), byte(random.Uint32()), byte(random.Uint32()))
			case 3:
				data = []byte{254}
			case 4:
				data = append([]byte{1, 12}, make([]byte, 12)...)
			case 5:
				data = append([]byte{255, 10}, []byte("ADOBE-TEST")...)
			default:
				data = []byte{byte(random.Uint32())}
			}
			for range random.IntN(4) {
				size := 1 + random.IntN(5)
				data = append(data, byte(size))
				for range size {
					data = append(data, byte(random.Uint32()))
				}
			}
			data = append(data, 0, 0xa5)
			if random.IntN(3) == 0 {
				data = data[:random.IntN(len(data)+1)]
			}
			add(data, random.IntN(2))
		}
	}
	for i, got := range check.LeanRows("godiff-gif-extensions", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-gif-extensions-*.json")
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
	if err := os.Setenv("GOLEAN_GIF_EXTENSIONS_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/gif/extensions/testdata/extensions_test.go"
	if err := check.TestInPackage("image/gif", "TestGoLeanGIFExtensions", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GIF extension, graphics control and block decoding on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
