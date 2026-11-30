package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type compressor struct {
	io.Writer
	closeError error
}

func (c compressor) Close() error { return c.closeError }

func main() {
	rows := []struct {
		name, want, wrong   string
		dir, fail, previous bool
	}{
		{"\xff\x00Z", "8:0:255,0,90", "8:0:239,191,189,0,90", false, false, false},
		{"", "8:0:", "0:0:", false, false, false},
		{"dir/", "8:0:100,105,114,47", "0:0:100,105,114,47", true, false, false},
		{"sink", "8:1:115,105,110,107", "8:0:115,105,110,107", false, true, false},
		{"next", "8:1:110,101,120,116", "8:0:110,101,120,116", false, false, true},
	}
	var input strings.Builder
	for i, row := range rows {
		var content bytes.Buffer
		w := zip.NewWriter(&content)
		cause := errors.New("review compressor sentinel")
		calls := 0
		w.RegisterCompressor(zip.Deflate, func(dest io.Writer) (io.WriteCloser, error) {
			calls++
			if row.fail {
				return nil, cause
			}
			return compressor{Writer: dest}, nil
		})
		if row.previous {
			w.RegisterCompressor(99, func(dest io.Writer) (io.WriteCloser, error) {
				return compressor{Writer: dest, closeError: cause}, nil
			})
			if _, err := w.CreateHeader(&zip.FileHeader{Name: "previous", Method: 99}); err != nil {
				log.Fatal(err)
			}
		}
		out, err := w.Create(row.name)
		result := 0
		if row.fail || row.previous {
			if err != cause || out != nil {
				log.Fatalf("row %d: returned (%v,%v), want (nil,sentinel)", i, out, err)
			}
			result = 1
		} else {
			if err != nil || out == nil {
				log.Fatalf("row %d: returned (%v,%v), want writer", i, out, err)
			}
			if err := w.Flush(); err != nil {
				log.Fatal(err)
			}
			data := content.Bytes()
			if len(data) < 30+len(row.name) || binary.LittleEndian.Uint32(data) != 0x04034b50 ||
				int(binary.LittleEndian.Uint16(data[26:])) != len(row.name) || string(data[30:30+len(row.name)]) != row.name {
				log.Fatalf("row %d: local header did not preserve exact name %q", i, row.name)
			}
			wantMethod := uint16(zip.Deflate)
			if row.dir {
				wantMethod = zip.Store
			}
			if got := binary.LittleEndian.Uint16(data[8:]); got != wantMethod {
				log.Fatalf("row %d: stored method %d, want %d", i, got, wantMethod)
			}
		}
		wantCalls := 1
		if row.previous || row.dir {
			wantCalls = 0
		}
		if calls != wantCalls {
			log.Fatalf("row %d: Deflate callback count %d, want %d", i, calls, wantCalls)
		}
		fmt.Fprint(&input, result)
		for _, b := range []byte(row.name) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-zip-writer-create", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want || got == row.wrong {
			log.Fatalf("row %d: got %q, want %q, reject %q", i, got, row.want, row.wrong)
		}
	}
	fmt.Printf("%d pinned Writer.Create controls rejected %d altered receipts\n", len(rows), len(rows))
}
