package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode    int
	Scratch bool
	Input   []byte
	Want    string
}

func main() {
	probes := []struct {
		mode, storage, wrong           int
		scratch, cleared, wrongCleared bool
		input                          []byte
	}{
		{0, 0, 2, true, false, false, nil},
		{0, 1, 2, true, false, false, []byte{0xff}},
		{0, 1, 3, false, false, false, []byte{0}},
		{0, 2, 3, true, false, false, bytes.Repeat([]byte{0xa1}, 32)},
		{0, 3, 2, true, false, false, bytes.Repeat([]byte{0xa1}, 33)},
		{1, 4, 3, false, false, false, []byte{0xff, 0, 0x80}},
		{1, 0, 4, false, false, false, nil},
		{2, 2, 2, true, true, false, nil},
		{2, 2, 2, true, true, false, bytes.Repeat([]byte{0xa1}, 31)},
		{2, 3, 2, true, false, true, bytes.Repeat([]byte{0xa1}, 33)},
		{2, 3, 4, false, false, false, []byte{0, 0xff}},
	}
	file, err := os.CreateTemp("", "golean-byte-string-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	out := gob.NewEncoder(file)
	var input bytes.Buffer
	var wants, wrongs []string
	for _, p := range probes {
		list := make([]string, len(p.input))
		scratch := 0
		if p.scratch {
			scratch = 1
		}
		fmt.Fprint(&input, p.mode, " ", scratch)
		for i, b := range p.input {
			list[i] = strconv.Itoa(int(b))
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		payload := strings.Join(list, ",")
		want := fmt.Sprintf("%d|%t|%s", p.storage, p.cleared, payload)
		wrong := fmt.Sprintf("%d|%t|%s", p.wrong, p.wrongCleared, payload)
		wants, wrongs = append(wants, want), append(wrongs, wrong)
		must(out.Encode(fixture{p.mode, p.scratch, p.input, want}))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_BYTE_STRING", file.Name()))
	const base = "difftest/runtime/byte-string/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanByteString", base+"export_test.go", base+"conversion_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-byte-string", len(probes), &input) {
		if got != wants[i] || got == wrongs[i] {
			log.Fatalf("row %d: got %q, want %q, reject %q", i, got, wants[i], wrongs[i])
		}
	}
	fmt.Printf("%d pinned byte/string controls rejected %d altered receipts\n", len(probes), len(probes))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
