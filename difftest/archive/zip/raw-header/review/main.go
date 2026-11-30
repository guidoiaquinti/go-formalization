package main

import (
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, NameLength, ExtraLength, Previous, FailAt, Initial, Limit int
	Version, Flags, Method, ModifiedTime, ModifiedDate              uint16
	CRC                                                             uint32
	Compressed, Uncompressed                                        uint64
	Raw, Duplicate, Directory                                       bool
	Want                                                            string
}

type probe struct {
	label string
	row   fixture
	wrong string
}

func call(stage int, literal string) string {
	raw, err := hex.DecodeString(strings.ReplaceAll(literal, " ", ""))
	must(err)
	state := make([]string, len(raw))
	for i, b := range raw {
		state[i] = strconv.Itoa(int(b))
	}
	return fmt.Sprintf("%d:%d:%s", stage, len(raw), strings.Join(state, ","))
}

func flags(b bool) int {
	if b {
		return 1
	}
	return 0
}

func main() {
	legacy := call(1, "504b0304 0d00 0000 0000 0000 0000 78563412 ffffffff 01000000 0100 0000")
	zip64 := call(1, "504b0304 2d00 0000 0000 0000 0000 78563412 ffffffff ffffffff 0100 1500")
	sizes := call(4, "0100 1000 0700000000000000 0000000001000000")
	reversed := call(4, "0100 1000 0000000001000000 0700000000000000")
	descriptor := call(1, "504b0304 0d00 0800 0000 0000 0000 00000000 00000000 00000000 0100 0100")
	simple := call(1, "504b0304 0d00 0000 0000 0000 0000 00000000 00000000 00000000 0100 0000")
	wrappedLength := call(1, "504b0304 2d00 0000 0000 0000 0000 78563412 ffffffff ffffffff 0100 1300")
	simpleExtra := call(1, "504b0304 0d00 0000 0000 0000 0000 00000000 00000000 00000000 0100 0100")
	trailingEmpty := ";2:1:;3:0:;4:0:"
	trailingExtra := ";2:1:;3:1:;"
	checks := []probe{
		{"name before extra", fixture{NameLength: 65536, ExtraLength: 65536, Want: "1|"}, "2|"},
		{"exact 32-bit ceiling", fixture{NameLength: 1, Version: 13, Raw: true, CRC: 0x12345678, Compressed: 0xffffffff, Uncompressed: 1, Limit: 30, Want: "0|" + legacy + trailingEmpty},
			"0|" + zip64 + trailingExtra + sizes},
		{"ZIP64 uncompressed first", fixture{NameLength: 1, ExtraLength: 1, Version: 13, Raw: true, CRC: 0x12345678, Compressed: 1 << 32, Uncompressed: 7, Limit: 30,
			Want: "0|" + zip64 + trailingExtra + sizes}, "0|" + zip64 + trailingExtra + reversed},
		{"descriptor clears CRC and sizes", fixture{NameLength: 1, ExtraLength: 1, Version: 13, Flags: 8, Raw: true, CRC: 0x12345678, Compressed: 1 << 32, Uncompressed: 7, Limit: 30,
			Want: "0|" + descriptor + trailingExtra + "4:0:"}, "0|" + zip64 + trailingExtra + sizes},
		{"ZIP64 total extra length wraps", fixture{NameLength: 1, ExtraLength: 65535, Version: 13, Raw: true, CRC: 0x12345678, Compressed: 1 << 32, Uncompressed: 7, Limit: 30,
			Want: "0|" + wrappedLength + ";2:1:;3:65535:;" + sizes}, "2|"},
		{"first write error stops", fixture{NameLength: 1, Version: 13, Raw: true, FailAt: 2, Limit: 1, Want: "3|" + simple + ";2:1:"},
			"3|" + simple + trailingEmpty},
		{"close error before duplicate", fixture{Mode: 1, Previous: 3, Duplicate: true, Want: "4:1:1"}, "5:2:0"},
		{"live previous writer closes", fixture{Mode: 1, Previous: 2, Duplicate: true, Want: "5:1:1"}, "5:2:0"},
		{"already closed stays closed", fixture{Mode: 1, Previous: 1, Duplicate: true, Want: "5:1:0"}, "5:1:1"},
		{"earlier identical pointer allowed", fixture{Mode: 1, Previous: 2, Want: "0:1:1"}, "5:1:1"},
		{"create appends before validation", fixture{Mode: 2, NameLength: 65536, Compressed: 1 << 32, Uncompressed: 7, Initial: 103, Want: "0:0:0|1|4294967295:7|103|0|103|"},
			"0:0:0|1|17:29|-|0|103|"},
		{"create preparation failure leaves header and offset", fixture{Mode: 2, NameLength: 65536, Compressed: 1 << 32, Uncompressed: 7, Initial: 103, Previous: 3, Duplicate: true,
			Want: "4:1:1|4|17:29|-|0|103|"}, "4:1:1|4|4294967295:7|103|0|103|"},
		{"create directory writer", fixture{Mode: 2, NameLength: 1, Version: 13, Previous: 2, Directory: true, Initial: 103, Limit: 2,
			Want: "0:1:1|0|0:0|103|1|106|" + simple + trailingEmpty}, "0:1:1|0|0:0|103|2|106|" + simple + trailingEmpty},
		{"create successful ordinary file", fixture{Mode: 2, NameLength: 1, Version: 13, Initial: 103, Limit: 2,
			Want: "0:0:0|0|0:0|103|2|106|" + simple + trailingEmpty}, "0:0:0|0|0:0|103|1|106|" + simple + trailingEmpty},
		{"create retains append and partial count on sink error", fixture{Mode: 2, NameLength: 1, ExtraLength: 1, Version: 13, Initial: 103, Limit: 2, FailAt: 3,
			Want: "0:0:0|3|0:0|103|0|107|" + simpleExtra + ";2:1:;3:1:"}, "0:0:0|3|0:0|-|0|103|" + simpleExtra + ";2:1:;3:1:"},
	}
	f, err := os.CreateTemp("", "golean-zip-raw-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range checks {
		r := c.row
		must(enc.Encode(r))
		fmt.Fprintln(&input, r.Mode, r.NameLength, r.ExtraLength, r.Version, r.Flags, r.Method, r.ModifiedTime, r.ModifiedDate, r.CRC,
			r.Compressed, r.Uncompressed, flags(r.Raw), r.Previous, flags(r.Duplicate), r.FailAt, flags(r.Directory), r.Initial, r.Limit)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_RAW_HEADER", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanRawHeader", "difftest/archive/zip/raw-header/testdata/raw_header_test.go"))
	for i, got := range check.LeanRows("godiff-zip-raw-header", len(checks), &input) {
		c := checks[i]
		if got != c.row.Want || got == c.wrong {
			log.Fatalf("%s: observed %q, want %q, reject %q", c.label, got, c.row.Want, c.wrong)
		}
	}
	fmt.Printf("%d pinned Go and Lean raw ZIP header controls rejected %d altered receipts\n", len(checks), len(checks))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
