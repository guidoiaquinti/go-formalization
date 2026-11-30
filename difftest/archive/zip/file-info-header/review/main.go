package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Name          string
	Size, Seconds int64
	Nanos, Offset int
	Mode          uint32
	Want          string
}

func main() {
	rows := []struct {
		fixture
		clock [6]int
		wrong string
	}{
		{
			fixture{"x\x00\xff/", -1, 315532801, 900, 19800, 0x8000016d,
				"18446744073709551615:4294967295:315532801:900:33:0:768:1097662481:120,0,255,47"},
			[6]int{1980, 1, 1, 0, 0, 1},
			"18446744073709551615:4294967295:315532801:900:33:11200:768:1097662481:120,0,255,47",
		},
		{
			fixture{"", math.MaxUint32, 315532803, 0, -3600, 0o200,
				"4294967295:4294967295:315532803:0:33:1:768:2155872256:"},
			[6]int{1980, 1, 1, 0, 0, 3},
			"4294967295:4294967295:315532803:0:33:2:768:2155872256:",
		},
		{
			fixture{"../name", 1 << 32, 315532799, 999999999, 0, 0,
				"4294967296:4294967295:315532799:999999999:65439:49021:768:2147483649:46,46,47,110,97,109,101"},
			[6]int{1979, 12, 31, 23, 59, 59},
			"4294967296:0:315532799:999999999:65439:49021:768:2147483649:46,46,47,110,97,109,101",
		},
		{
			fixture{"a", math.MinInt64, 315532800, 0, -43200, 0,
				"9223372036854775808:4294967295:315532800:0:33:0:768:2147483649:97"},
			[6]int{1980, 1, 1, 0, 0, 0},
			"0:0:315532800:0:33:0:768:2147483649:97",
		},
	}
	f, err := os.CreateTemp("", "golean-zip-file-info-header-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, row.Size, " ", row.Seconds, " ", row.Nanos)
		for _, value := range row.clock {
			fmt.Fprint(&input, " ", value)
		}
		fmt.Fprint(&input, " ", row.Mode)
		for _, value := range []byte(row.Name) {
			fmt.Fprint(&input, " ", value)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_FILE_INFO_HEADER", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanFileInfoHeader",
		"difftest/archive/zip/file-info-header/testdata/file_info_header_test.go"))
	for i, got := range check.LeanRows("godiff-zip-file-info-header", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].wrong {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].wrong)
		}
	}
	log.Printf("%d independent Go and Lean fixtures rejected %d incorrect header outcomes", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
