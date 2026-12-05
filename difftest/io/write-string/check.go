package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type bytesWriter struct {
	payload []byte
	count   int
	err     error
	calls   int
}

func (w *bytesWriter) Write(p []byte) (int, error) {
	w.calls++
	w.payload = bytes.Clone(p)
	return w.count, w.err
}

type stringWriter struct {
	bytesWriter
	calls   int
	payload string
}

func (w *stringWriter) WriteString(s string) (int, error) {
	w.calls++
	w.payload = s
	return w.count, w.err
}

func main() {
	var input strings.Builder
	var rows []string
	errFixture := errors.New("fixture write error")
	record := func(payload []byte, direct bool, count, tag int) {
		text := string(payload)
		var failure error
		if tag != 0 {
			failure = errFixture
		}
		writer := &stringWriter{bytesWriter: bytesWriter{count: count, err: failure}}
		var endpoint io.Writer = &writer.bytesWriter
		route, directTag := "bytes", 0
		if direct {
			endpoint = writer
			route, directTag = "string", 1
		}
		got, err := io.WriteString(endpoint, text)
		if got != count || err != failure {
			log.Fatalf("input=%x direct=%t: Go=(%d, %v), want (%d, %v)", payload, direct, got, err, count, failure)
		}
		if direct {
			if writer.calls != 1 || writer.bytesWriter.calls != 0 || writer.payload != text {
				log.Fatalf("input=%x: incorrect StringWriter dispatch", payload)
			}
		} else if writer.calls != 0 || writer.bytesWriter.calls != 1 || !bytes.Equal(writer.bytesWriter.payload, payload) {
			log.Fatalf("input=%x: incorrect byte writer dispatch", payload)
		}
		fmt.Fprintf(&input, "%d %d %d", directTag, count, tag)
		for _, b := range payload {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		rows = append(rows, fmt.Sprintf("%s %d %d", route, count, tag))
	}
	for _, data := range [][]byte{nil, {0}, {0xff, 0x80}, []byte("ç😀")} {
		for _, direct := range []bool{false, true} {
			record(data, direct, len(data), 0)
			record(data, direct, len(data)/2, 1)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			data := make([]byte, random.IntN(96))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			tag, count := random.IntN(2), len(data)
			if tag != 0 {
				count = random.IntN(len(data) + 1)
			}
			record(data, random.IntN(2) == 1, count, tag)
		}
	}
	for i, got := range check.LeanRows("godiff-io-write-string", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d WriteString cases matched in Go and Lean\n", len(rows))
}
