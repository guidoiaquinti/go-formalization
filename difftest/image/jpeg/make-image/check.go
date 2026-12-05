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
	add := func(n, w, h, x, y int, factors [8]int) {
		maxH, maxV := 1, 1
		for i := range n {
			maxH = max(maxH, factors[2*i])
			maxV = max(maxV, factors[2*i+1])
		}
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d", n, w, h, x, y, maxH, maxV)
		for _, factor := range factors {
			fmt.Fprintf(&input, " %d", factor)
		}
		input.WriteByte('\n')
		count++
	}
	for _, n := range []int{1, 3, 4} {
		for _, h := range []int{1, 2, 3, 4} {
			for _, v := range []int{1, 2, 3} {
				factors := [8]int{h, v, 1, 1, 1, 1, 3, 1}
				add(n, 19, 17, 1, 1, factors)
				add(n, 0, 17, 1, 1, factors)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var factors [8]int
			for i := range factors {
				factors[i] = 1 + random.IntN(4)
			}
			n := []int{1, 3, 4}[random.IntN(3)]
			add(n, random.IntN(40), random.IntN(40), random.IntN(3), random.IntN(3), factors)
		}
	}

	output := check.LeanRows("godiff-jpeg-make-image", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-make-image-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n")) {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JPEG_MAKE_IMAGE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/make-image/testdata/make_image_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGMakeImage", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG image layout on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
