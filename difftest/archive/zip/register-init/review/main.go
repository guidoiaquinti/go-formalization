package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	rows := []struct {
		method      uint16
		want, wrong string
	}{
		{0, "1:3", "2:4"},
		{8, "2:4", "1:3"},
		{1, "0:0", "1:3"},
		{7, "0:0", "2:4"},
		{9, "0:0", "2:4"},
		{65535, "0:0", "1:3"},
	}
	var input strings.Builder
	for _, row := range rows {
		fmt.Fprintln(&input, row.method)
		publicRoundTrip(row.method, row.want != "0:0")
	}
	for i, got := range check.LeanRows("godiff-zip-register-init", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want || got == row.wrong {
			log.Fatalf("method %d: got %q, want %q", row.method, got, row.want)
		}
	}
	log.Printf("%d literal initializer receipts rejected %d alternatives; public ZIP codecs checked", len(rows), len(rows))
}

func publicRoundTrip(method uint16, builtin bool) {
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	entry, err := writer.CreateHeader(&zip.FileHeader{Name: "binary", Method: method})
	if !builtin {
		if entry != nil || err != zip.ErrAlgorithm {
			log.Fatalf("unregistered method %d returned %v, %v", method, entry, err)
		}
		return
	}
	must(err)
	raw := bytes.Repeat([]byte{0xff, 0, 0x80, 3}, 257)
	if _, err = entry.Write(raw); err != nil {
		log.Fatal(err)
	}
	must(writer.Close())
	reader, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	must(err)
	if len(reader.File) != 1 || reader.File[0].Method != method {
		log.Fatalf("missing method %d entry", method)
	}
	f := reader.File[0]
	decoded, err := f.Open()
	must(err)
	got, err := io.ReadAll(decoded)
	must(err)
	must(decoded.Close())
	if !bytes.Equal(got, raw) {
		log.Fatalf("method %d decoded wrong bytes", method)
	}
	compressed, err := f.OpenRaw()
	must(err)
	if method == zip.Deflate {
		stream := flate.NewReader(compressed)
		defer stream.Close()
		compressed = stream
	}
	got, err = io.ReadAll(compressed)
	must(err)
	if !bytes.Equal(got, raw) {
		log.Fatalf("method %d emitted wrong raw stream", method)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
