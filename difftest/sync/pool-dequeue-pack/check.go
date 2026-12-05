package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	const dir = "difftest/sync/pool-dequeue-pack/testdata/"
	var input bytes.Buffer
	var expected []uint64
	appendCase := func(head, tail uint32) {
		var halves [8]byte
		binary.BigEndian.PutUint32(halves[:4], head)
		binary.BigEndian.PutUint32(halves[4:], tail)
		word := binary.BigEndian.Uint64(halves[:])
		fmt.Fprintln(&input, head, tail, word)
		expected = append(expected, word)
	}
	boundaries := []uint32{0, 1, 0x7fffffff, 0x80000000, 0xfffffffe, 0xffffffff}
	for _, head := range boundaries {
		for _, tail := range boundaries {
			appendCase(head, tail)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(random.Uint32(), random.Uint32())
		}
	}

	for i, got := range check.LeanRows("godiff-sync-pool-dequeue-pack", len(expected), bytes.NewReader(input.Bytes())) {
		word := expected[i]
		want := fmt.Sprintf("%d %d %d", word, uint32(word>>32), uint32(word))
		if got != want {
			return fmt.Errorf("word %#x: Lean pack/head/tail %q, want %q", word, got, want)
		}
	}

	tmp, err := os.MkdirTemp("", "golean-pool-dequeue-pack-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_POOL_DEQUEUE_PACK_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("sync", "TestGoLeanPoolDequeuePack",
		dir+"export_test.go", dir+"pack_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean pack and unpack cases matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
