package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"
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
	for _, file := range []string{"", ".", "..", "dir", "dir/", "dir/page", "dir//page", "./dir/page", "dir/page/", "dir/missing", "dir/\x00"} {
		add(file)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			file := "dir/" + strings.Repeat("/", rng.Intn(4))
			switch i % 4 {
			case 0:
				file += "page"
			case 1:
				file += fmt.Sprintf("missing-%x", rng.Uint64())
			case 2:
				file += fmt.Sprintf("missing-\\%x/", rng.Uint64())
			case 3:
				file += fmt.Sprintf("\xff-%x", rng.Uint64())
			}
			add(file)
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-read-file-os", len(rows), &wire) {
		r := rows[i]
		if want := render(r.Base) + "|" + render(r.Path); got != want {
			return fmt.Errorf("row %d path %q: Lean %q, expected %q", i, r.Path, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-template-file-os-*")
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
	if err := os.Setenv("GOLEAN_TEMPLATE_FILE_OS", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("html/template", "TestGoLeanReadFileOS", "difftest/html/template/read-file-os/testdata/file_test.go")
}
func main() {
	if runtime.GOOS == "windows" || runtime.GOOS == "plan9" {
		fmt.Println("requires Unix pathname rules")
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
