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
	add := func(verb rune, text string) {
		fmt.Fprint(&input, verb)
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	spaces := []string{"", "\r\n", " \t", "\u2003", "\r ", "\u0085"}
	bodies := []string{"", "t", "T", "tr", "tru", "true", "TrUe!", "trx", "tX",
		"f", "F", "fa", "fal", "fals", "false", "FaLsE!", "falsX", "0", "1",
		"2", "界", "\xff", "?!"}
	verbs := []rune("tvs界")
	for _, verb := range verbs {
		for _, space := range spaces {
			for _, body := range bodies {
				add(verb, space+body)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := []byte(spaces[random.IntN(len(spaces))] + bodies[random.IntN(len(bodies))])
			for range random.IntN(5) {
				text = append(text, byte(random.Uint32()))
			}
			add(verbs[random.IntN(len(verbs))], string(text))
		}
	}
	output := check.LeanRows("godiff-fmt-scan-bool", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scan-bool-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCAN_BOOL_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scan-bool/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScanBool", dir+"export_test.go", dir+"bool_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt boolean scanning on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
