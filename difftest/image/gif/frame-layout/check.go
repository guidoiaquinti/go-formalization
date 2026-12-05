package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	ScreenWidth, ScreenHeight, Width, Height, Seed int
	Data                                           []byte
	Want                                           string
}

func descriptor(left, top, width, height uint16, field byte) []byte {
	var data []byte
	for _, value := range []uint16{left, top, width, height} {
		data = binary.LittleEndian.AppendUint16(data, value)
	}
	return append(data, field, 42)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d", tc.ScreenWidth, tc.ScreenHeight, tc.Width, tc.Height, tc.Seed)
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for i := 0; i <= 10; i++ {
		add(testCase{ScreenWidth: 65535, ScreenHeight: 65535, Width: 5, Height: i, Seed: 250, Data: descriptor(65535, 65535, 0, 0, 255)[:i]})
	}
	add(testCase{ScreenWidth: 65534, ScreenHeight: 65534, Width: 1, Height: 5, Data: descriptor(65535, 65535, 0, 0, 255)})
	add(testCase{ScreenWidth: 65535, ScreenHeight: 65535, Width: 0, Height: 32, Data: descriptor(65535, 0, 1, 1, 255)})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			w, h := random.IntN(10), random.IntN(17)
			data := descriptor(uint16(random.IntN(12)), uint16(random.IntN(12)), uint16(w), uint16(h), byte(random.Uint32()))
			if random.IntN(4) == 0 {
				data = data[:random.IntN(len(data)+1)]
			}
			add(testCase{ScreenWidth: random.IntN(25), ScreenHeight: random.IntN(25), Width: w, Height: h, Seed: random.IntN(256), Data: data})
		}
	}
	for i, got := range check.LeanRows("godiff-gif-frame-layout", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-gif-frame-layout-*.json")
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
	if err := os.Setenv("GOLEAN_GIF_FRAME_LAYOUT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/gif/frame-layout/testdata/frame_layout_test.go"
	if err := check.TestInPackage("image/gif", "TestGoLeanGIFFrameLayout", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GIF frame layout on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
