package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"hash/crc32"
	"log"
	"math"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Position, Size uint64
	Sticky, Err    int
	CRC            uint32
	Prefix, Data   []byte
	HasDescriptor  bool
	Descriptor     []byte
	Want           string
}

func main() {
	rows := []struct {
		name string
		fixture
		wrong string
	}{
		{"sticky checksum", fixture{Position: 3, Size: 5, Sticky: 4, Data: []byte("x"),
			Want: "0:4:3:4:0:0:0:0|0:4:3:4:0:0:0:0"}, "1:0:4:4:1:1:0:0|0:4:4:4:0:0:0:0"},
		{"oversize is not sticky", fixture{Position: 2, Size: 2, Data: []byte("x"),
			Want: "0:5:3:0:1:1:0:0|0:5:4:0:1:1:0:0"}, "0:5:3:5:1:1:0:0|0:5:3:5:0:0:0:0"},
		{"early EOF retries", fixture{Size: 2, Err: 1, Data: []byte("x"),
			Want: "0:2:1:0:1:1:0:0|1:1:2:1:1:1:0:0"}, "0:2:1:2:1:1:0:0|0:2:1:2:0:0:0:0"},
		{"backend error sticks", fixture{Size: 2, Err: 3, Data: []byte("x"),
			Want: "1:3:1:3:1:1:0:0|0:3:1:3:0:0:0:0"}, "1:3:1:0:1:1:0:0|1:3:2:0:1:1:0:0"},
		{"header CRC mismatch", fixture{Size: 1, Err: 1, CRC: 1, Data: []byte("x"),
			Want: "1:4:1:4:1:1:1:0|0:4:1:4:0:0:0:0"}, "1:1:1:1:1:1:0:0|0:1:1:1:0:0:0:0"},
		{"descriptor CRC zero checked", fixture{Err: 1, HasDescriptor: true, Descriptor: make([]byte, 12),
			Want: "0:1:0:1:1:1:1:12|0:1:0:1:0:0:0:0"}, "0:1:0:1:1:1:0:12|0:1:0:1:0:0:0:0"},
		{"descriptor EOF converted", fixture{Size: 1, Err: 1, Data: []byte("x"), HasDescriptor: true,
			Want: "1:2:1:2:1:1:0:0|0:2:1:2:0:0:0:0"}, "1:1:1:1:1:1:0:0|0:1:1:1:0:0:0:0"},
		{"native count wraps", fixture{Position: math.MaxUint64, Err: 1, Data: []byte("x"),
			Want: "1:1:0:1:1:1:0:0|0:1:0:1:0:0:0:0"}, "0:5:18446744073709551615:0:1:1:0:0|0:5:18446744073709551615:0:1:1:0:0"},
	}
	file, err := os.CreateTemp("", "golean-zip-checksum-read-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		one := crc32.ChecksumIEEE(row.Data)
		two := crc32.Update(one, crc32.IEEETable, row.Data)
		present := 0
		if row.HasDescriptor {
			present = 1
		}
		fmt.Fprint(&input, row.Position, " ", row.Size, " ", row.Sticky, " ", len(row.Data), " ", row.Err,
			" ", row.CRC, " ", one, " ", two, " ", present)
		for _, b := range row.Descriptor {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_CHECKSUM_READ", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanChecksumRead", "difftest/archive/zip/checksum-read/testdata/checksum_test.go"))
	for i, got := range check.LeanRows("godiff-zip-checksum-read", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].wrong {
			log.Fatalf("%s: got %q, want %q, alternative %q", rows[i].name, got, rows[i].Want, rows[i].wrong)
		}
	}
	log.Printf("%d fixed Go and Lean receipts rejected %d altered outcomes", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
