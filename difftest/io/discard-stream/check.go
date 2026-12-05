package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type scriptedRead struct{ count, tag int }

type scriptedReader struct {
	steps []scriptedRead
	err   error
	calls int
}

func (r *scriptedReader) Read(p []byte) (int, error) {
	r.calls++
	if len(p) != 8192 {
		log.Fatalf("discard requested %d bytes, want 8192", len(p))
	}
	if len(r.steps) == 0 {
		return 0, io.EOF
	}
	step := r.steps[0]
	r.steps = r.steps[1:]
	clear(p[:step.count])
	switch step.tag {
	case 1:
		return step.count, io.EOF
	case 2:
		return step.count, r.err
	default:
		return step.count, nil
	}
}

func main() {
	var input strings.Builder
	var rows []string
	writer, ok := io.Discard.(io.StringWriter)
	if !ok {
		log.Fatal("pinned discard no longer implements StringWriter")
	}
	readerFrom, ok := io.Discard.(io.ReaderFrom)
	if !ok {
		log.Fatal("pinned discard no longer implements ReaderFrom")
	}
	errFixture := errors.New("fixture read failure")
	write := func(payload []byte) {
		if got, err := writer.WriteString(string(payload)); got != len(payload) || err != nil {
			log.Fatalf("WriteString(%x)=(%d, %v), want (%d, nil)", payload, got, err, len(payload))
		}
		input.WriteByte('0')
		for _, b := range payload {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		rows = append(rows, fmt.Sprintf("%d true", len(payload)))
	}
	read := func(script []scriptedRead) {
		request := &scriptedReader{steps: script, err: errFixture}
		var want int64
		wantCalls, wantTag := len(script)+1, 0
		for i, step := range script {
			want += int64(step.count)
			if step.tag != 0 {
				wantCalls = i + 1
				if step.tag == 2 {
					wantTag = 2
				}
				break
			}
		}
		var wantError error
		if wantTag == 2 {
			wantError = errFixture
		}
		if got, err := readerFrom.ReadFrom(request); got != want || err != wantError || request.calls != wantCalls {
			log.Fatalf("ReadFrom(%v)=(%d, %v) in %d calls, want (%d, %v) in %d calls", script, got, err, request.calls, want, wantError, wantCalls)
		}
		input.WriteByte('1')
		for _, step := range script {
			fmt.Fprintf(&input, " %d %d", step.count, step.tag)
		}
		input.WriteByte('\n')
		rows = append(rows, fmt.Sprintf("%d %d", want, wantTag))
	}
	for _, payload := range [][]byte{nil, {0}, {0xff, 0x80}, []byte("ç😀")} {
		write(payload)
	}
	for _, script := range [][]scriptedRead{nil, {{0, 0}, {8192, 1}}, {{8192, 0}, {1, 2}, {7, 0}}, {{0, 2}}} {
		read(script)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			payload := make([]byte, random.IntN(96))
			for j := range payload {
				payload[j] = byte(random.Uint32())
			}
			write(payload)
			script := make([]scriptedRead, random.IntN(7))
			for j := range script {
				script[j] = scriptedRead{random.IntN(8193), random.IntN(3)}
			}
			read(script)
		}
	}
	for i, got := range check.LeanRows("godiff-io-discard-stream", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d cases per discard method matched in Go and Lean\n", len(rows)/2)
}
