package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct {
	Rune, Size, ReadError, UnreadError int
	Want                               string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func oracle(c input) string {
	errors := []string{"", "EOF", "scanner error"}
	read := errors[c.ReadError]
	if c.ReadError == 0 && c.Size != 1 {
		read = fmt.Sprintf("invalid rune %#U", rune(c.Rune))
	}
	return fmt.Sprintf("%d|%s|%s", byte(c.Rune), read, errors[c.UnreadError])
}

func main() {
	f, err := os.CreateTemp("", "golean-byte-reader-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, c.Rune, c.Size, c.ReadError, c.UnreadError)
		}
		for i, got := range check.LeanRows("godiff-math-big-byte-reader", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			c.Want = oracle(c)
			if got != c.Want {
				log.Fatalf("%s %+v: Lean %q", label, c, got)
			}
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d byte-reader observations\n", label, len(rows))
	}
	var fixed []input
	for _, r := range []rune{0, 9, 10, 32, 39, 65, 127, 128, 160, 161, 233, 0x301, 0x200d, 0x2028, 0x4e00, 0xfffd, 0x10000, 0x1f600, utf8.MaxRune} {
		for _, size := range []int{0, 1, 2, 3, 4} {
			for read := range 3 {
				for unread := range 3 {
					fixed = append(fixed, input{int(r), size, read, unread, ""})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]input, 5000)
			for i := range rows {
				scalar := r.Intn(utf8.MaxRune + 1 - 2048)
				if scalar >= 0xd800 {
					scalar += 2048
				}
				size := utf8.RuneLen(rune(scalar))
				if i%7 == 0 {
					size = r.Intn(5)
				}
				read := 0
				if i%9 == 0 {
					read = 1 + r.Intn(2)
				}
				rows[i] = input{scalar, size, read, r.Intn(3), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_BYTE_READER", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanByteReader", "difftest/math/big/byte-reader/testdata/reader_test.go"))
}
