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
	add := func(ch int32, data []byte) {
		fmt.Fprint(&input, ch)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	for value := range 256 {
		add(int32(value), []byte{byte(value)})
	}
	for _, s := range []string{"", "_", "0_", "0X_A", "0xA_F", "0b_1", "0o_8", "1__2", "1e_2", "1_é", "12.3_4", "0x_"} {
		add(-1, []byte(s))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var data []byte
			if random.IntN(2) == 0 {
				data = []byte([]string{"", "0x", "0X", "0o", "0B", "09"}[random.IntN(6)])
			}
			const alphabet = "0123789abcdefABCDEF_pP+-xXoObB."
			for range random.IntN(25) {
				if random.IntN(6) == 0 {
					data = append(data, byte(random.Uint32()))
				} else {
					data = append(data, alphabet[random.IntN(len(alphabet))])
				}
			}
			ch := int32(random.Uint32())
			if random.IntN(2) == 0 {
				ch = int32(random.IntN(256))
			}
			add(ch, data)
		}
	}
	output := check.LeanRows("godiff-scanner-numeric-helpers", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-scanner-numeric-helpers-*")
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
	if err := os.Setenv("GOLEAN_SCANNER_NUMERIC_HELPERS_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/text/scanner/numeric-helpers/testdata/numeric_helpers_test.go"
	if err := check.TestInPackage("text/scanner", "TestGoLeanScannerNumericHelpers", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched scanner numeric helpers on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
