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
	Mode, Error, Count                 int
	Enabled                            bool
	CRC, Compressed, Uncompressed      uint32
	LargeCompressed, LargeUncompressed uint64
	Data                               []byte
	Want                               string
}

func main() {
	const crc = 0x12345678
	const ordinary = "80,75,7,8,120,86,52,18,4,0,0,0,9,0,0,0"
	const wide = "80,75,7,8,120,86,52,18,5,0,0,0,0,0,0,0,0,0,0,0,1,0,0,0"
	unsigned := []byte{120, 86, 52, 18, 4, 0, 0, 0, 9, 0, 0, 0, 3}
	signed := append([]byte{80, 75, 7, 8}, unsigned...)
	cases := []fixture{
		{Error: 1, Count: 1, CRC: crc, Data: unsigned[:3], Want: "3|2"},
		{Error: 1, Count: 1, CRC: crc, Data: signed[:4], Want: "4|1"},
		{Error: 3, Count: 2, CRC: crc, Data: signed[:5], Want: "5|3"},
		{Error: 1, Count: 3, CRC: crc, Data: unsigned, Want: "12|0"},
		{Error: 1, Count: 3, CRC: crc, Data: signed, Want: "16|0"},
		{Error: 1, Count: 6, CRC: crc + 1, Data: unsigned, Want: "12|4"},
		{Mode: 1, Error: 3, Count: 0, CRC: crc, Want: "skip|0"},
		{Mode: 1, Enabled: true, CRC: crc, Compressed: 4, Uncompressed: 9,
			LargeCompressed: 0xffffffff, LargeUncompressed: 17, Want: ordinary + "|0"},
		{Mode: 1, Error: 3, Count: 1, Enabled: true, CRC: crc, Compressed: 4, Uncompressed: 9,
			LargeCompressed: 5, LargeUncompressed: 1 << 32, Want: wide + "|3"},
	}
	f, err := os.CreateTemp("", "golean-zip-descriptor-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range cases {
		must(enc.Encode(c))
		if c.Mode == 0 {
			fmt.Fprint(&input, c.Mode, " ", c.Error, " ", c.CRC)
			for _, value := range c.Data {
				fmt.Fprint(&input, " ", value)
			}
			fmt.Fprintln(&input)
			continue
		}
		var enabled int
		if c.Enabled {
			enabled = 1
		}
		fmt.Fprintln(&input, c.Mode, enabled, c.CRC, c.Compressed, c.Uncompressed,
			c.LargeCompressed, c.LargeUncompressed, c.Error)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_DATA_DESCRIPTOR", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanDataDescriptor",
		"difftest/archive/zip/data-descriptor/testdata/descriptor_test.go"))
	rows := check.LeanRows("godiff-zip-data-descriptor", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	mutations := []struct {
		row    int
		result string
	}{
		{0, "3|1"}, {1, "4|2"}, {2, "5|2"}, {3, "13|0"}, {4, "12|4"}, {5, "12|0"},
		{6, ordinary + "|3"}, {7, wide + "|0"}, {8, ordinary + "|3"}, {8, wide + "|0"},
	}
	for _, m := range mutations {
		if rows[m.row] == m.result {
			log.Fatalf("fixture %d did not distinguish %q", m.row, m.result)
		}
	}
	fmt.Println("Nine fixed Go and Lean data descriptor fixtures distinguished ten altered outcomes.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
