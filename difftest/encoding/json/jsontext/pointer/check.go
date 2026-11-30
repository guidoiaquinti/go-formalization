package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Pointer, Child, Token, Want string
	Stop, SecondStop            int
}

func main() {
	f, err := os.CreateTemp("", "go-lean-jsontext-pointer-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []row) {
		var wire bytes.Buffer
		for _, r := range rows {
			fmt.Fprint(&wire, r.Stop, " ", r.SecondStop)
			for _, s := range []string{r.Pointer, r.Child, r.Token} {
				fmt.Fprint(&wire, " -2")
				for _, b := range []byte(s) {
					fmt.Fprint(&wire, " ", b)
				}
			}
			fmt.Fprintln(&wire)
		}
		for i, got := range check.LeanRows("godiff-jsontext-pointer", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d JSON pointer cases\n", label, len(rows))
	}
	var fixed []row
	for _, p := range []string{"", "/", "//", "a", "a/b", "/~", "/~01", "/a/~1/", "/\ufffd", "/\xef\xbf", "/😀", "/\xff\x00"} {
		for _, child := range []string{"", p, p + "x", p + "/child", "/a/b"} {
			for _, tok := range []string{"", "~0", "~1", "~~01/", "\xff\xfe", "\x00", "\ufffd", "😀"} {
				for _, stop := range []int{0, 1, 2, 8} {
					fixed = append(fixed, row{Pointer: p, Child: child, Token: tok, Stop: stop, SecondStop: (stop + 1) % 4})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		opaque := func() string { b := make([]byte, rng.Intn(24)); rng.Read(b); return string(b) }
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				p, child, tok := opaque(), opaque(), opaque()
				if i%3 != 0 {
					p = "/" + p + "/~0/" + tok
				}
				if i%4 == 0 {
					child = p + "/" + child
				}
				if i%4 == 1 {
					child = p + child
				}
				rows[i] = row{Pointer: p, Child: child, Token: tok, Stop: rng.Intn(8), SecondStop: rng.Intn(8)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONTEXT_POINTER", f.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanPointer", "difftest/encoding/json/jsontext/pointer/testdata/pointer_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
