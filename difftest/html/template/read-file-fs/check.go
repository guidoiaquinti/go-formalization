package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct{ Path, Base string }

func contractBase(file string) string {
	if file == "" {
		return "."
	}
	components := strings.FieldsFunc(file, func(r rune) bool { return r == '/' })
	if len(components) == 0 {
		return "/"
	}
	return components[len(components)-1]
}

func render(s string) string {
	items := make([]string, len(s))
	for i, b := range []byte(s) {
		items[i] = strconv.Itoa(int(b))
	}
	return strings.Join(items, ",")
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(file string) {
		rows = append(rows, fixture{file, contractBase(file)})
		wire.WriteByte('0')
		for _, b := range []byte(file) {
			fmt.Fprint(&wire, " ", b)
		}
		wire.WriteByte('\n')
	}
	for _, file := range []string{"", "/", "//", ".", "..", "a/", "a//b///", "/a/../", "a\\b", "//\xff/", "a\x00/b"} {
		add(file)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			file := make([]byte, rng.Intn(32))
			for i := range file {
				if rng.Intn(4) == 0 {
					file[i] = '/'
				} else {
					file[i] = byte(rng.Intn(256))
				}
			}
			add(string(file))
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-read-file-fs", len(rows), &wire) {
		r := rows[i]
		if want := render(r.Base) + "|" + render(r.Path); got != want {
			return fmt.Errorf("row %d path %q: Lean %q, expected %q", i, r.Path, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-template-file-fs-*")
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
	if err := os.Setenv("GOLEAN_TEMPLATE_FILE_FS", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("html/template", "TestGoLeanReadFileFS", "difftest/html/template/read-file-fs/testdata/file_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
