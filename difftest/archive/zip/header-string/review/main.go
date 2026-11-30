package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Name, Want           string
	Wide                 uint64
	Legacy, Attrs        uint32
	Creator, Date, Clock uint16
	Seconds              int64
	Nanos                int32
	Modified             bool
}

func wire(s string) string {
	parts := make([]string, len(s))
	for i, b := range []byte(s) {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func main() {
	rows := []struct {
		label string
		fixture
		clock       [6]int
		want, wrong string
	}{
		{"legacy size and DOS leap day", fixture{Name: "p/date", Legacy: 42, Date: 44<<9 | 2<<5 | 29, Clock: 12<<11 | 34<<5 | 28},
			[6]int{2024, 2, 29, 12, 34, 56}, "-rw-rw-rw- 42 2024-02-29 12:34:56 date", "-rw-rw-rw- 0 2024-02-29 12:34:56 date"},
		{"UTC and minimum signed size", fixture{Name: "p/s", Wide: math.MaxInt64 + 1, Creator: 3 << 8, Attrs: 0x81a40000, Seconds: 0, Nanos: 999999999, Modified: true},
			[6]int{1970, 1, 1, 0, 0, 0}, "-rw-r--r-- -9223372036854775808 1970-01-01 00:00:00 s", "-rw-r--r-- -9223372036854775808 1970-01-01 05:30:00 s"},
		{"opaque basename and directory mark", fixture{Name: "root/\xff\x00/", Legacy: 7, Creator: 3 << 8, Attrs: 0x41ed0000, Seconds: 1, Modified: true},
			[6]int{1970, 1, 1, 0, 0, 1}, "drwxr-xr-x 7 1970-01-01 00:00:01 \xff\x00/", "drwxr-xr-x 7 1970-01-01 00:00:01 root/\xff\x00/"},
		{"unclipped year and read-only DOS", fixture{Name: "wide", Attrs: 1, Seconds: 253402300800, Modified: true},
			[6]int{10000, 1, 1, 0, 0, 0}, "-r--r--r-- 0 10000-01-01 00:00:00 wide", "-rw-rw-rw- 0 10000-01-01 00:00:00 wide"},
		{"zero uses calendar fallback", fixture{},
			[6]int{1979, 11, 30, 0, 0, 0}, "-rw-rw-rw- 0 1979-11-30 00:00:00 .", "-rw-rw-rw- 0 0001-01-01 00:00:00 ."},
	}
	file, err := os.CreateTemp("", "golean-zip-header-string-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, row := range rows {
		c := row.fixture
		c.Want = wire(row.want)
		must(enc.Encode(c))
		fmt.Fprint(&input, c.Legacy, " ", c.Wide, " ", c.Creator, " ", c.Attrs)
		for _, value := range row.clock {
			fmt.Fprint(&input, " ", value)
		}
		for _, b := range []byte(c.Name) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_HEADER_STRING", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanHeaderString", "difftest/archive/zip/header-string/testdata/string_test.go"))
	for i, got := range check.LeanRows("godiff-zip-header-string", len(rows), &input) {
		row := rows[i]
		if got != wire(row.want) || got == wire(row.wrong) {
			log.Fatalf("%s: Lean bytes %q, want %q", row.label, got, row.want)
		}
	}
	log.Printf("%d independent header strings rejected %d altered outcomes", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
