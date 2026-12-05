package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	add := func(sampling [6]int, w, h, y, vertical, seed int) {
		for _, x := range sampling {
			fmt.Fprintf(&input, "%d ", x)
		}
		fmt.Fprintf(&input, "%d %d %d %d %d\n", w, h, y, vertical, seed)
		count++
	}
	fixed := [][6]int{
		{1, 1, 1, 1, 1, 1}, {2, 1, 1, 1, 1, 1}, {4, 1, 1, 1, 1, 1},
		{1, 1, 1, 2, 1, 1}, {2, 1, 1, 2, 1, 1}, {4, 1, 1, 2, 1, 1},
		{1, 1, 2, 1, 1, 1}, {3, 2, 2, 1, 1, 1}, {1, 1, 1, 1, 1, 2}, {1, 1, 1, 3, 2, 2},
	}
	for _, factors := range fixed {
		for _, origin := range []int{0, 1, 2, 3} {
			for _, vertical := range []int{1, 2} {
				add(factors, 7, 5, origin, vertical, 251)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			factors := fixed[random.IntN(6)]
			if random.IntN(2) == 0 {
				for i := range factors {
					factors[i] = 1 + random.IntN(4)
				}
			}
			add(factors, random.IntN(10), random.IntN(10), random.IntN(6), 1+random.IntN(2), random.IntN(256))
		}
	}

	output := check.LeanRows("godiff-jpeg-rgb-conversion", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-rgb-conversion-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n")) {
		if _, err := fmt.Fprintf(file, "%s %s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JPEG_RGB_CONVERSION_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/rgb-conversion/testdata/rgb_conversion_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGRGBConversion", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG RGB conversion on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
