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
	Mode         int
	Quoted       string
	Suffix, Want string
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	escape := strings.NewReplacer("~", "~0", "/", "~1")
	alphabet := []rune{'a', '~', '/', '"', '\\', '\x00', '\n', '<', 'é', '😀', '\u2028'}
	add := func(mode int, name string, suffix string) {
		if mode != 3 {
			suffix = ""
		}
		quoted, _ := json.Marshal(name)
		want := suffix + "/" + escape.Replace(name)
		rows = append(rows, fixture{mode, string(quoted), suffix, want})
		fmt.Fprint(&input, mode, " ", len(suffix))
		for _, b := range []byte(suffix + string(quoted)) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	suffixes := []string{"", "/", "/leaf/~1", "/😀/0"}
	for mode := range 4 {
		for _, name := range []string{"", "~", "/", "~1", "~/", "\x00", "<&", "😀", "\"\\\n"} {
			add(mode, name, "/leaf/~1")
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			var name strings.Builder
			for range rng.Intn(12) {
				name.WriteRune(alphabet[rng.Intn(len(alphabet))])
			}
			add(rng.Intn(4), name.String(), suffixes[rng.Intn(len(suffixes))])
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-wrap-object-name", len(rows), &input) {
		row := rows[i]
		octets := make([]string, len(row.Want))
		for j, b := range []byte(row.Want) {
			octets[j] = strconv.Itoa(int(b))
		}
		want := fmt.Sprintf("%t|%s", row.Mode == 3, strings.Join(octets, ","))
		if got != want {
			return fmt.Errorf("row %d %+v: Lean returned %q, want %q", i, row, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-wrap-object-name-*")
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
	if err := os.Setenv("GOLEAN_WRAP_OBJECT_NAME", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanWrapObjectName",
		"difftest/encoding/json/jsontext/wrap-object-name/testdata/name_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
