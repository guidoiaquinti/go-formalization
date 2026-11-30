package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Env, First, Second, Embedded int
	Name, Want                         string
}

func main() {
	const unique = "GoLeanRegion/UniqueZone"
	const shipped = "Etc/UTC"
	rows := []fixture{
		{1, 3, 3, 3, 3, unique, "zone:101"},
		{1, 2, 0, 3, 3, unique, "zone:303"},
		{1, 1, 2, 0, 0, unique, "io"},
		{1, 2, 1, 0, 0, unique, "io"},
		{1, 0, 0, 0, 0, "Local", "local"},
		{1, 3, 3, 3, 3, "a..b", "invalid"},
		{0, 0, 1, 3, 3, unique, "zone:303"},
		{0, 0, 1, 2, 2, unique, "malformed"},
		{0, 0, 0, 0, 3, shipped, "zone:404"},
		{0, 0, 0, 0, 0, shipped, "zone:0"},
		{2, 0, 0, 0, 0, unique, "0"},
		{2, 0, 0, 0, 101, unique, "101"},
	}
	f, err := os.CreateTemp("", "golean-zone-loader-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		archive := 0
		if c.Name == shipped {
			archive = 1
		}
		fmt.Fprint(&input, c.Mode, " ", c.Env, " ", c.First, " ", c.Second, " ", c.Embedded, " ", archive)
		for _, b := range []byte(c.Name) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(encoder.Encode(c))
	}
	must(f.Close())
	got := check.LeanRows("godiff-time-zone-loader", len(rows), &input)
	for i, result := range got {
		if result != rows[i].Want {
			log.Fatalf("row %d got %q, want %q", i, result, rows[i].Want)
		}
	}
	mutations := []struct {
		row   int
		wrong string
	}{
		{0, "zone:202"},  // fallback first
		{1, "io"},        // abort on environment error
		{2, "malformed"}, // retain environment parser error
		{3, "malformed"}, // replace prior environment I/O error
		{4, "unknown"},   // bypass reserved name
		{5, "zone:101"},  // skip name validation
		{6, "malformed"}, // abort on an earlier parse error
		{7, "embedded"},  // return last non-ENOENT failure
		{8, "zone:0"},    // consult shipped archive first
		{9, "unknown"},   // omit shipped fallback
		{10, "17"},       // ignore registration with nil
		{11, "17"},       // preserve old callback
	}
	for _, m := range mutations {
		if got[m.row] == m.wrong {
			log.Fatalf("row %d accepted %q", m.row, m.wrong)
		}
	}
	must(os.Setenv("GOLEAN_TIME_ZONE_LOADER", f.Name()))
	const files = "difftest/time/zone-loader/testdata/"
	must(check.TestInPackage("time", "TestGoLeanZoneLoader", files+"export_test.go", files+"loader_test.go"))
	fmt.Printf("Time zone loader: %d fixed Go and Lean fixtures rejected %d altered outcomes\n", len(rows), len(mutations))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
