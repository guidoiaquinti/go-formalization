package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Present     bool
	Length, Sub int
	Word        uint64
	Storage     []byte
	Want        [9]string
}

func main() {
	const target = "godiff-zip-buffer-primitives"
	storage := []byte{19, 37, 61, 83, 107, 131, 157, 181, 199}
	cases := []fixture{
		{},
		{Present: true},
		{Present: true, Length: 0, Sub: 1, Storage: storage},
		{Present: true, Length: 8, Sub: -1, Word: 0xfedcba9876543210, Storage: storage},
		{Present: true, Length: 8, Sub: 3, Word: 0xfedcba9876543210, Storage: storage},
	}
	for _, width := range []int{1, 2, 4, 8} {
		cases = append(cases, fixture{Present: true, Length: width - 1, Sub: width, Word: 0xfedcba9876543210,
			Storage: storage})
	}

	file, err := os.CreateTemp("", "golean-zip-buffer-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	var rejected [9]int
	for i := range cases {
		c := &cases[i]
		present := 0
		if c.Present {
			present = 1
		}
		for method := range c.Want {
			want := observe(*c, method, false)
			c.Want[method] = want
			if observe(*c, method, true) != want {
				rejected[method]++
			}
			fmt.Fprint(&input, method, " ", present, " ", c.Length, " ", c.Sub, " ", c.Word)
			for _, b := range c.Storage {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	if want := [9]int{5, 4, 3, 2, 5, 5, 5, 5, 5}; rejected != want {
		log.Fatalf("mutant disagreements %v, want %v", rejected, want)
	}
	must(os.Setenv("GOLEAN_ZIP_BUFFER_PRIMITIVES", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanBufferPrimitives", "difftest/archive/zip/buffer-primitives/testdata/primitives_test.go"))
	rows := check.LeanRows(target, 9*len(cases), &input)
	for i, got := range rows {
		if want := cases[i/9].Want[i%9]; got != want {
			log.Fatalf("fixture %d, method %d: Lean returned %q, want %q", i/9, i%9, got, want)
		}
	}
	fmt.Printf("%d independent fixtures matched pinned Go and Lean for all nine buffer methods. Mutant disagreements %v.\n", len(cases), rejected)
}

func observe(c fixture, method int, mutant bool) string {
	backing := bytes.Clone(c.Storage)
	finish := func(head string, consumed, length int) string {
		return head + "|" + view(c.Present, backing[consumed:], length) + "|" + wire(backing)
	}
	if method == 4 {
		limit := c.Length
		if mutant {
			limit = len(backing)
		}
		if c.Sub < 0 || c.Sub > limit {
			return finish("panic", 0, c.Length)
		}
		return finish("sub:"+view(c.Present, backing, c.Sub), c.Sub, max(0, c.Length-c.Sub))
	}
	writing := method > 4
	index := method
	if writing {
		index -= 5
	}
	width := 1 << index
	if c.Length < width {
		if mutant && writing {
			for i := range c.Length {
				backing[i] = byte(c.Word >> (8 * i))
			}
		}
		return finish("panic", 0, c.Length)
	}
	if writing {
		for i := range width {
			shift := i
			if mutant {
				shift = width - 1 - i
			}
			backing[i] = byte(c.Word >> (8 * shift))
		}
		if mutant && width == 1 {
			return finish("write", 0, c.Length)
		}
		return finish("write", width, c.Length-width)
	}
	var value uint64
	for i := range width {
		shift := i
		if mutant {
			shift = width - 1 - i
		}
		value |= uint64(backing[i]) << (8 * shift)
	}
	if mutant && width == 1 {
		return finish(fmt.Sprintf("value:%d", value), 0, c.Length)
	}
	return finish(fmt.Sprintf("value:%d", value), width, c.Length-width)
}

func view(present bool, storage []byte, length int) string {
	if !present {
		return "nil"
	}
	return fmt.Sprintf("%d:%d:%s", length, len(storage), wire(storage[:length]))
}

func wire(data []byte) string {
	cells := make([]string, len(data))
	for i, b := range data {
		cells[i] = strconv.Itoa(int(b))
	}
	return strings.Join(cells, ",")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
