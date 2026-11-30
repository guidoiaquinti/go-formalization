package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Size, Initial, Offset, Requested int
	Exists                                 bool
	Want                                   string
}

func main() {
	rows := []fixture{
		{0, 4, 1, -2, 3, true, "read-only|3:4|4:2:short read|EBADF"},
		{0, 4, 2, -5, 0, true, "read-only|0:2|2:0:EINVAL|EBADF"},
		{0, 4, 2, 8, 0, true, "read-only|0:2|8:0:ok|EBADF"},
		{0, 4, 0, 0, 1, false, "ENOENT|EBADF|-:0:EBADF|EBADF"},
		{1, 0, 0, 0, 0, true, "nil"},
		{1, 10485760, 0, 0, 0, true, "10485760"},
		{1, 10485761, 0, 0, 0, true, "size"},
	}
	f, err := os.CreateTemp("", "golean-zone-files-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		present := 0
		if c.Exists {
			present = 1
		}
		fmt.Fprintln(&input, c.Mode, present, c.Size, c.Initial, c.Offset, c.Requested)
		must(encoder.Encode(c))
	}
	must(f.Close())
	got := check.LeanRows("godiff-time-zone-files", len(rows), &input)
	for i, result := range got {
		if result != rows[i].Want {
			log.Fatalf("row %d got %q, want %q", i, result, rows[i].Want)
		}
	}
	mutations := []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "read-write"},
		{3, 0, "EBADF"},
		{0, 1, "3:1"},
		{0, 2, "1:0:EINVAL"},
		{0, 2, "4:2:ok"},
		{2, 2, "2:0:ok"},
		{0, 3, "open"},
		{4, 0, "0"},
		{5, 0, "size"},
		{6, 0, "10485761"},
	}
	for _, m := range mutations {
		if strings.Split(got[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.col, m.wrong)
		}
	}
	must(os.Setenv("GOLEAN_TIME_ZONE_FILES", f.Name()))
	const data = "difftest/time/zone-files/testdata/"
	must(check.TestInPackage("time", "TestGoLeanZoneFiles", data+"export_test.go", data+"files_test.go"))
	fmt.Printf("Time zone files: %d fixed native and Lean fixtures rejected %d altered outputs\n", len(rows), len(mutations))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
