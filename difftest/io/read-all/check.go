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

var failures = []error{nil, io.EOF, errors.New("fixture read failure")}

type step struct {
	data []byte
	tag  int
}

type scriptReader struct {
	steps []step
	read  int
}

func (r *scriptReader) Read(p []byte) (int, error) {
	r.read++
	if len(r.steps) == 0 {
		return 0, io.EOF
	}
	current := &r.steps[0]
	n := copy(p, current.data)
	current.data = current.data[n:]
	if len(current.data) != 0 {
		return n, nil
	}
	err := failures[current.tag]
	r.steps = r.steps[1:]
	return n, err
}

func main() {
	var input strings.Builder
	var rows []string
	record := func(script []step) {
		var want []byte
		wantTag := 0
		for _, current := range script {
			want = append(want, current.data...)
			if current.tag != 0 {
				if current.tag != 1 {
					wantTag = current.tag
				}
				break
			}
		}
		reader := &scriptReader{steps: append([]step(nil), script...)}
		got, err := io.ReadAll(reader)
		if got == nil || !bytes.Equal(got, want) || err != failures[wantTag] {
			log.Fatalf("profile %d: ReadAll returned %d bytes, err=%v and nil=%t, want %d bytes and %v",
				len(rows), len(got), err, got == nil, len(want), failures[wantTag])
		}
		var expected strings.Builder
		fmt.Fprint(&expected, wantTag)
		for _, b := range want {
			fmt.Fprintf(&expected, " %d", b)
		}
		fmt.Fprint(&input, 0)
		for _, current := range script {
			fmt.Fprintf(&input, " %d %d", len(current.data), current.tag)
			for _, b := range current.data {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		input.WriteByte('\n')
		rows = append(rows, expected.String())
	}
	for _, size := range []int{0, 1, 479, 480, 511, 512, 513, 4000} {
		for _, tag := range []int{1, 2} {
			record([]step{{nil, 0}, {bytes.Repeat([]byte{0xa5}, size), tag}, {[]byte{7}, 0}})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			script := make([]step, random.IntN(7))
			for i := range script {
				data := make([]byte, random.IntN(17))
				for j := range data {
					data[j] = byte(random.Uint32())
				}
				script[i] = step{data, random.IntN(3)}
			}
			record(script)
		}
	}
	for i, got := range check.LeanRows("godiff-io-read-all", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d ReadAll profiles matched in Go and Lean\n", len(rows))
}
