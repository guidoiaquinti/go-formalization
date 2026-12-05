package main

import (
	"bytes"
	"fmt"
	"hash/maphash"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	const want = "8 128"
	var profiles int
	compare := func(h *maphash.Hash, value byte) {
		profiles++
		if got := fmt.Sprintf("%d %d", h.Size(), h.BlockSize()); got != want {
			log.Fatalf("profile %d: Go=%q, want %q", profiles, got, want)
		}
		present := 0
		if h != nil {
			present = 1
		}
		fmt.Fprintf(&input, "%d %d\n", present, value)
	}

	compare(nil, 0)
	compare(new(maphash.Hash), 0)
	for _, length := range []int{1, 127, 128, 129, 256, 257} {
		h := new(maphash.Hash)
		data := bytes.Repeat([]byte{0xff}, length)
		if n, err := h.Write(data); n != length || err != nil {
			log.Fatalf("Write(%d bytes) returned (%d, %v)", length, n, err)
		}
		compare(h, 0xff)
		h.Reset()
		compare(h, 0xff)
	}

	for i, got := range check.LeanRows("godiff-maphash-sizes", profiles, &input) {
		if got != want {
			log.Fatalf("profile %d: Lean=%q, want %q", i+1, got, want)
		}
	}
	fmt.Printf("maphash Hash.Size and Hash.BlockSize matched %d receiver profiles\n", profiles)
}
