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
	add := func(valid, transform, w, h, ox, oy, hd, vd, flags, seed int) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d\n",
			valid, transform, w, h, ox, oy, hd, vd, flags, seed)
		count++
	}
	ratios := [][2]int{{1, 1}, {2, 1}, {2, 2}, {1, 2}, {4, 1}, {4, 2}}
	for valid := range 2 {
		for _, transform := range []int{0, 1, 2, 255} {
			for _, ratio := range ratios {
				for flags := range 8 {
					add(valid, transform, 7, 5, 3, 5, ratio[0], ratio[1], flags, 251)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			ratio := ratios[random.IntN(len(ratios))]
			transform := random.IntN(2) * random.IntN(256)
			add(random.IntN(2), transform, random.IntN(9), random.IntN(9),
				random.IntN(6), random.IntN(6), ratio[0], ratio[1], random.IntN(8), random.IntN(256))
		}
	}

	output := check.LeanRows("godiff-jpeg-apply-black", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-apply-black-*")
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
	if err := os.Setenv("GOLEAN_JPEG_APPLY_BLACK_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/apply-black/testdata/apply_black_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGApplyBlack", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG black plane conversion on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
