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
	add := func(cursor, unreadable int, a uint32, n int, mask uint32) {
		fmt.Fprintf(&input, "%d %d %d %d %d\n", cursor, unreadable, a, n, mask)
		count++
	}
	for unreadable := range 3 {
		for _, n := range []int{0, 7, 8, 9, 15, 16, 31, 32} {
			for _, word := range []uint32{0, 1, 0x80000000, 0xffffffff} {
				add(unreadable, unreadable, word, n, word)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			cursor := random.IntN(4097)
			add(cursor, random.IntN(min(cursor, 2)+1), random.Uint32(), random.IntN(33), random.Uint32())
		}
	}
	output := check.LeanRows("godiff-jpeg-unread-stuffed", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-unread-stuffed-*")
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
	if err := os.Setenv("GOLEAN_JPEG_UNREAD_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/unread-stuffed/testdata/unread_stuffed_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGUnreadStuffed", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG unread state on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
