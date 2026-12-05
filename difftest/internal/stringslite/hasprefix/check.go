package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	input, err := os.CreateTemp("", "golean-stringslite-affix-")
	if err != nil {
		return err
	}
	defer os.Remove(input.Name())
	defer input.Close()
	var rows bytes.Buffer
	var expected []string
	emit := func(mode int, text, key []byte, output string) {
		fmt.Fprint(&rows, mode, " ", len(key))
		for _, data := range [][]byte{key, text} {
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		fmt.Fprintln(&rows)
		expected = append(expected, output)
	}
	search := func(text, key []byte) {
		index := -1
		before, after := text, []byte(nil)
		for i := 0; i <= len(text)-len(key); i++ {
			if string(text[i:i+len(key)]) == string(key) {
				index, before, after = i, text[:i], text[i+len(key):]
				break
			}
		}
		emit(6, text, key, strconv.Itoa(index))
		emit(7, text, key, fmt.Sprintf("%t:x%x:x%x", index >= 0, before, after))
	}
	single := func(text []byte, key byte) {
		index := -1
		for i, value := range text {
			if value == key {
				index = i
				break
			}
		}
		emit(8, text, []byte{key}, strconv.Itoa(index))
		emit(9, text, nil, fmt.Sprintf("%t:x%x", len(text) > 0, text))
	}
	add := func(text, affix []byte, suffix bool) {
		mode, want := 0, bytes.HasPrefix(text, affix)
		if suffix {
			mode, want = 1, bytes.HasSuffix(text, affix)
		}
		result := text
		if want {
			if suffix {
				result = text[:len(text)-len(affix)]
			} else {
				result = text[len(affix):]
			}
		}
		emit(mode, text, affix, strconv.FormatBool(want))
		emit(mode+2, text, affix, fmt.Sprintf("x%x", result))
		emit(mode+4, text, affix, fmt.Sprintf("%t:x%x", want, result))
	}
	values := []string{"", "a", "ab", "abc", "aa", "\x00", "\xff", "\xc3", "é"}
	for _, text := range values {
		for _, prefix := range values {
			add([]byte(text), []byte(prefix), false)
			add([]byte(text), []byte(prefix), true)
			search([]byte(text), []byte(prefix))
			var key byte
			if prefix != "" {
				key = prefix[0]
			}
			single([]byte(text), key)
		}
	}
	for value := range 256 {
		add([]byte{byte(value), 0}, []byte{byte(value)}, false)
		add([]byte{0, byte(value)}, []byte{byte(value)}, true)
		search([]byte{0, byte(value), 0}, []byte{byte(value)})
		single([]byte{byte(value), 0, byte(value)}, byte(value))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for sample := range 20_000 {
			text := make([]byte, random.IntN(129))
			for i := range text {
				text[i] = byte(random.Uint32())
			}
			length := random.IntN(len(text) + 1)
			prefix := bytes.Clone(text[:length])
			suffix := bytes.Clone(text[len(text)-length:])
			switch sample % 4 {
			case 1:
				prefix = append(prefix, byte(random.Uint32()))
				suffix = append(suffix, byte(random.Uint32()))
			case 2:
				if length > 0 {
					position := random.IntN(length)
					prefix[position] ^= 1
					suffix[position] ^= 1
				}
			case 3:
				prefix = append(bytes.Clone(text), 0)
				suffix = prefix
			}
			add(text, prefix, false)
			add(text, suffix, true)
			start := random.IntN(len(text) + 1)
			key := text[start : start+random.IntN(len(text)-start+1)]
			if sample%2 == 0 {
				key = prefix
			}
			search(text, key)
			probe := byte(random.Uint32())
			if len(key) > 0 {
				probe = key[0]
			}
			single(text, probe)
		}
	}
	data := rows.Bytes()
	lean := check.LeanRows("godiff-stringslite-hasprefix", len(expected), bytes.NewReader(data))
	for i, want := range expected {
		if lean[i] != want {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, lean[i], want)
		}
	}
	// The overlay fixture reads the same byte pairs and checks the same expected results.
	rowData := bytes.Split(data, []byte{'\n'})
	for i, want := range expected {
		if _, err := fmt.Fprintf(input, "%s %s\n", want, rowData[i]); err != nil {
			return err
		}
	}
	if err := input.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_STRINGSLITE_AFFIX_INPUT", input.Name()); err != nil {
		return err
	}
	const fixture = "difftest/internal/stringslite/hasprefix/testdata/prefix_test.go"
	if err := check.TestInPackage("internal/stringslite", "TestGoLeanAffix", fixture); err != nil {
		return err
	}
	fmt.Printf("stringslite: %d raw-byte pairs each agreed, seeds 17, 103, 2027\n", len(expected)/10)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
