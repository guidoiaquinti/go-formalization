package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct {
	Precision int
	Want      string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-sqrt-storage-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	const count = 8193
	var text strings.Builder
	for _, width := range []int{32, 64} {
		for prec := range count {
			fmt.Fprintln(&text, width, prec)
		}
	}
	for i, got := range check.LeanRows("godiff-math-big-sqrt-storage", 2*count, strings.NewReader(text.String())) {
		prec := i % count
		width := 32 * (1 + i/count)
		fullWords := prec / width
		capacity := 0
		if fullWords != 0 {
			capacity = (fullWords + 2) * 2
		}
		want := fmt.Sprintf("%d:%d:%t|3:53:true", fullWords*2, capacity, fullWords == 0)
		if got != want {
			log.Fatalf("width %d precision %d: %q expected %q", width, prec, got, want)
		}
		if width == strconv.IntSize {
			must(enc.Encode(input{prec, want}))
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SQRT_STORAGE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanSqrtStorage", "difftest/math/big/sqrt-storage/testdata/storage_test.go"))
}
