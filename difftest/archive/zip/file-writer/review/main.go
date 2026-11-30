package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Written        int
	RawCount, Compressed int64
	Prefix, Data         []byte
	Want                 string
}

func main() {
	const descriptor32 = "80,75,7,8,17,0,0,0,18,0,0,0,19,0,0,0"
	const descriptor64 = "80,75,7,8,0,0,0,0,0,0,0,0,1,0,0,0,29,0,0,0,0,0,0,0"
	cases := []fixture{
		{61, 0, 9, 4, nil, []byte("x"), "0:1:9:0:0|1:1:0:17:18:19:5:11:22:none"},
		{8, 1, math.MaxInt64, 29, []byte("1234"), []byte("56789"),
			"1:2:9223372036854775808:3421780262:2|1:0:1:2615402659:4294967295:4294967295:29:9223372036854775807:45:none"},
		{62, 0, 6, 2, nil, []byte("x"), "0:2:6:0:1|1:3:0:17:18:19:3:4:22:" + descriptor32},
		{20, 1, 6, 2, nil, []byte("x"), "1:0:7:2363233923:2|1:2:1:17:18:19:3:4:22:none"},
		{36, 0, 29, 1 << 32, nil, nil, "0:0:29:0:2|1:3:1:0:4294967295:4294967295:4294967296:29:45:" + descriptor64},
	}
	altered := []struct {
		row, column int
		value       string
	}{
		{0, 0, "0:2:9:0:1"},
		{0, 1, "1:2:1:17:18:19:5:11:22:none"},
		{1, 0, "1:2:9223372036854775808:3421846044:2"},
		{1, 0, "1:2:9223372036854775807:3421780262:2"},
		{2, 0, "0:2:6:2363233923:2"},
		{2, 1, "1:2:1:17:18:19:3:4:22:none"},
		{3, 1, "1:2:1:0:2:6:2:6:22:none"},
		{4, 1, "1:3:1:17:18:19:4294967297:31:22:none"},
		{4, 1, "1:3:1:0:4294967295:29:4294967296:29:45:" + descriptor64},
	}
	file, err := os.CreateTemp("", "golean-zip-file-writer-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		must(enc.Encode(c))
		crc := uint32(0)
		if len(c.Prefix) != 0 {
			crc = 2615402659
		}
		fmt.Fprint(&input, c.Mode&1, " ", c.Mode&2, " ", c.Mode&4, " ", c.Written, " ",
			c.Mode&8, " ", c.Mode&16, " ", c.Mode&32, " ", c.RawCount, " ", c.Compressed, " ", crc)
		for _, value := range c.Data {
			fmt.Fprint(&input, " ", value)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_FILE_WRITER", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanFileWriter",
		"difftest/archive/zip/file-writer/testdata/file_writer_test.go"))
	got := check.LeanRows("godiff-zip-file-writer", len(cases), &input)
	for i, row := range got {
		if row != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range altered {
		if strings.Split(got[m.row], "|")[m.column] == m.value {
			log.Fatalf("row %d column %d accepted an altered result", m.row, m.column)
		}
	}
	log.Printf("%d independently specified Go and Lean rows rejected %d altered outcomes", len(cases), len(altered))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
