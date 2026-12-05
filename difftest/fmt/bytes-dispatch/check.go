package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	var inputs []string
	add := func(width, prec, flags int, verb rune, data []byte) {
		if flags&128 != 0 {
			data = nil
		}
		prefix := fmt.Sprintf("%d %d %d %d", width, prec, flags, verb)
		fmt.Fprint(&input, prefix)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		inputs = append(inputs, prefix+" "+hex.EncodeToString(data))
		count++
	}
	corpus := []string{"", "界😀", "a`", "é\n", "é\t", "é\xff", "\x00", "\x80"}
	verbs := []rune("vdsxXqboOcUz界")
	for flags := range 256 {
		for _, verb := range verbs {
			for _, dimensions := range [][2]int{{0, 0}, {8, 0}, {8, 2}} {
				for _, data := range corpus {
					add(dimensions[0], dimensions[1], flags, verb, []byte(data))
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var data []byte
			for range random.IntN(10) {
				if random.IntN(4) == 0 {
					data = append(data, byte(random.Uint32()))
				} else {
					data = append(data, corpus[random.IntN(len(corpus))]...)
				}
			}
			add(random.IntN(100), random.IntN(24), random.IntN(256), verbs[random.IntN(len(verbs))], data)
		}
	}
	output := check.LeanRows("godiff-fmt-bytes-dispatch", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-bytes-dispatch-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range inputs {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FMT_BYTES_DISPATCH_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/bytes-dispatch/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtBytesDispatch", dir+"export_test.go", dir+"dispatch_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt byte-slice dispatch on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
