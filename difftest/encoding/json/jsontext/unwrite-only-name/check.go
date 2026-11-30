package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Quoted, Name     string
	Multi, Duplicate bool
}

func octets(s string) string {
	parts := make([]string, len(s))
	for i, b := range []byte(s) {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func run() error {
	const object = uint64(1) << 63
	var rows []fixture
	var want []string
	var wire bytes.Buffer
	add := func(quoted, name string, multi, duplicate int) {
		rows = append(rows, fixture{quoted, name, multi != 0, duplicate != 0})
		fmt.Fprint(&wire, object|1, " ", duplicate, " 123")
		if multi != 0 {
			fmt.Fprint(&wire, " 10 32 32")
		}
		for _, b := range []byte(quoted) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
		want = append(want, fmt.Sprintf("%d %t|123|%s", object, duplicate == 0, octets(name)))
	}
	for _, name := range []string{"", "name", "\x00", " \"\\\t", "é😀", "<>", "a\u2028b"} {
		quoted, _ := json.Marshal(name)
		for multi := range 2 {
			for duplicate := range 2 {
				add(string(quoted), name, multi, duplicate)
			}
		}
	}
	add(`"\u0061"`, "a", 1, 0)
	add(`"\ud83d\ude00"`, "😀", 0, 1)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		alphabet := []rune{'a', 'z', '\x00', '\r', '\t', ' ', '"', '\\', '<', '&', 'é', '😀', '\u2029'}
		for range 20_000 {
			var name strings.Builder
			for range rng.Intn(12) {
				name.WriteRune(alphabet[rng.Intn(len(alphabet))])
			}
			quoted, _ := json.Marshal(name.String())
			add(string(quoted), name.String(), rng.Intn(2), rng.Intn(2))
		}
	}
	for _, last := range []uint64{0, 1, object, object | 2} {
		fmt.Fprintln(&wire, last, 0, 123)
		want = append(want, "BUG: must be called on an object after writing first name")
	}
	for i, got := range check.LeanRows("godiff-jsontext-unwrite-only-name", len(want), &wire) {
		if got != want[i] {
			return fmt.Errorf("row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
	f, err := os.CreateTemp("", "golean-unwrite-name-*")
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
	if err := os.Setenv("GOLEAN_UNWRITE_NAME", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanUnwriteOnlyName", "difftest/encoding/json/jsontext/unwrite-only-name/testdata/unwrite_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
