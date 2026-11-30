package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Present           bool
	TZ, WantName      string
	Prior, WantOffset int
}

type probe struct {
	fixture
	found       bool
	wrongName   string
	wrongOffset int
}

func writeZone(path string, offset int) {
	data := make([]byte, 53)
	copy(data, "TZif")
	binary.BigEndian.PutUint32(data[36:], 1)
	binary.BigEndian.PutUint32(data[40:], 3)
	binary.BigEndian.PutUint32(data[44:], uint32(offset))
	copy(data[50:], "ZZ")
	must(os.MkdirAll(filepath.Dir(path), 0700))
	must(os.WriteFile(path, data, 0600))
}

func rowText(name string, offset int) string {
	codes := make([]string, len(name))
	for i := range len(name) {
		codes[i] = strconv.Itoa(int(name[i]))
	}
	return fmt.Sprintf("%s|%d", strings.Join(codes, ","), offset)
}

func flag(b bool) int {
	if b {
		return 1
	}
	return 0
}

func main() {
	dir, err := os.MkdirTemp("", "golean-init-local-review-*")
	must(err)
	defer os.RemoveAll(dir)
	first, second := filepath.Join(dir, "first"), filepath.Join(dir, "second")
	const candidate = "GoLeanIndependent/Selected"
	const fallback = "GoLeanIndependent/Fallback"
	writeZone(filepath.Join(first, candidate), 111)
	writeZone(filepath.Join(second, candidate), 222)
	writeZone(filepath.Join(second, fallback), 333)
	must(os.WriteFile(filepath.Join(first, fallback), []byte("malformed"), 0600))
	writeZone(filepath.Join(first, "UTC"), 444)
	absolute := filepath.Join(dir, "absolute")
	writeZone(absolute, -237)
	cases := []probe{
		{fixture{true, ":" + candidate, candidate, -17, 111}, true, candidate, 222},
		{fixture{true, fallback, fallback, -17, 333}, true, "UTC", -17},
		{fixture{true, "::" + candidate, "UTC", -17, -17}, false, candidate, 111},
		{fixture{true, ":" + absolute, absolute, -17, -237}, true, "Local", -237},
		{fixture{true, "UTC", "UTC", -17, -17}, false, "UTC", 444},
		{fixture{true, "", "UTC", -17, -17}, false, "UTC", 0},
		{fixture{true, filepath.Join(dir, "missing"), "UTC", -17, -17}, false, "Local", 0},
	}
	if data, err := os.ReadFile("/etc/localtime"); err == nil {
		if host, err := time.LoadLocationFromTZData("host", data); err == nil {
			_, offset := time.Unix(0, 0).In(host).Zone()
			cases = append(cases,
				probe{fixture{false, "", "Local", -17, offset}, true, "UTC", offset},
				probe{fixture{true, ":/etc/localtime", "Local", -17, offset}, true, "/etc/localtime", offset})
		}
	}
	f, err := os.CreateTemp("", "golean-init-local-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range cases {
		must(enc.Encode(c.fixture))
		found, offset := c.found, c.WantOffset
		// A UTC file exists but the explicit UTC spelling must bypass it.
		if c.TZ == "UTC" {
			found, offset = true, 444
		}
		fmt.Fprint(&input, flag(c.Present), " ", flag(found), " ", offset, " ", c.Prior)
		for i := range len(c.TZ) {
			fmt.Fprint(&input, " ", c.TZ[i])
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INIT_LOCAL_REVIEW_ROWS", f.Name()))
	must(os.Setenv("GOLEAN_INIT_LOCAL_REVIEW_FIRST", first))
	must(os.Setenv("GOLEAN_INIT_LOCAL_REVIEW_SECOND", second))
	const base = "difftest/time/init-local/testdata/"
	must(check.TestInPackage("time", "TestGoLeanInitLocalReview", base+"export_test.go", base+"review_test.go"))
	for i, got := range check.LeanRows("godiff-time-init-local", len(cases), &input) {
		c := cases[i]
		want, wrong := rowText(c.WantName, c.WantOffset), rowText(c.wrongName, c.wrongOffset)
		if got != want || got == wrong {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, want, wrong)
		}
	}
	fmt.Printf("%d pinned initLocal controls rejected %d altered receipts\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
