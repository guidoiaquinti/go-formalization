package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Prefix, Reversed, Want string
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	add := func(prefix string, tokens []string) {
		rev := slices.Clone(tokens)
		slices.Reverse(rev)
		reversed := strings.Join(rev, "")
		rows = append(rows, fixture{prefix, reversed, prefix + strings.Join(tokens, "")})
		fmt.Fprint(&input, len(prefix))
		for _, b := range []byte(prefix + reversed) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}

	for _, prefix := range []string{"", "/", "/parent/~0"} {
		for _, tokens := range [][]string{nil, {"/"}, {"/", "/"}, {"/a", "/bb"}, {"/~1", "/~0", "/"}, {"/😀", "/0"}} {
			add(prefix, tokens)
		}
	}
	alphabet := []string{"a", "9", "~0", "~1", "😀", "é", "\x00"}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			tokens := make([]string, rng.Intn(12))
			for i := range tokens {
				var b strings.Builder
				b.WriteByte('/')
				for range rng.Intn(10) {
					b.WriteString(alphabet[rng.Intn(len(alphabet))])
				}
				tokens[i] = b.String()
			}
			prefix := ""
			if len(tokens) > 0 && rng.Intn(2) == 0 {
				prefix, tokens = tokens[0], tokens[1:]
			}
			add(prefix, tokens)
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-pointer-suffix", len(rows), &input) {
		want := make([]string, len(rows[i].Want))
		for j, b := range []byte(rows[i].Want) {
			want[j] = strconv.Itoa(int(b))
		}
		if got != strings.Join(want, ",") {
			return fmt.Errorf("row %d %+v: Lean returned %q", i, rows[i], got)
		}
	}
	f, err := os.CreateTemp("", "golean-pointer-suffix-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_POINTER_SUFFIX", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanAppendPointerSuffix",
		"difftest/encoding/json/jsontext/append-pointer-suffix/testdata/suffix_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
