package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var errSink = errors.New("test sink failure")

type sink struct {
	bytes.Buffer
	limit int
}

func (s *sink) Write(data []byte) (int, error) {
	if s.limit < 0 {
		return s.Buffer.Write(data)
	}
	n, _ := s.Buffer.Write(data[:min(len(data), s.limit)])
	return n, errSink
}

func label(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, errSink):
		return "sink"
	case err.Error() == "csv: invalid field or comment delimiter":
		return "delimiter"
	default:
		return err.Error()
	}
}

func render(data []byte) string {
	fields := make([]string, len(data))
	for i, b := range data {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func run() error {
	var input bytes.Buffer
	var wants []string
	add := func(comma rune, crlf bool, limit int, record []string) error {
		line := 0
		if crlf {
			line = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d", comma, line, limit, len(record))
		for _, field := range record {
			fmt.Fprintf(&input, " %d", len(field))
			for _, b := range []byte(field) {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		fmt.Fprintln(&input)
		first := &sink{limit: limit}
		w := csv.NewWriter(first)
		if w.Comma != ',' || w.UseCRLF || w.Error() != nil {
			return errors.New("unexpected NewWriter defaults")
		}
		w.Comma, w.UseCRLF = comma, crlf
		initial := label(w.Write(record))
		before := label(w.Error())
		if first.Len() != 0 {
			return errors.New("short record was written before Flush")
		}
		w.Flush()
		after := label(w.Error())
		got := render(first.Bytes())
		w.Flush()
		if label(w.Error()) != after || render(first.Bytes()) != got {
			return errors.New("second flush changed output or error")
		}
		second := &sink{limit: limit}
		all := csv.NewWriter(second)
		all.Comma, all.UseCRLF = comma, crlf
		result := label(all.WriteAll([][]string{record, record}))
		wants = append(wants, strings.Join([]string{initial, before, after, got, result, label(all.Error()), render(second.Bytes())}, "|"))
		return nil
	}
	for _, comma := range []rune{',', 'λ', 0, '\n', '\ufffd'} {
		for _, crlf := range []bool{false, true} {
			for _, limit := range []int{-1, 0, 2, 100} {
				if err := add(comma, crlf, limit, []string{"", `\.`, "\u2003x", "\r\n", "a\"b", "aλb", "\xff"}); err != nil {
					return err
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			record := make([]string, random.IntN(5))
			for i := range record {
				field := make([]byte, random.IntN(10))
				for j := range field {
					field[j] = byte(random.Uint32())
				}
				record[i] = string(field)
			}
			comma := []rune{',', ';', 'λ', 0, '\ufffd'}[random.IntN(5)]
			if err := add(comma, random.IntN(2) == 0, random.IntN(5)-1, record); err != nil {
				return err
			}
		}
	}
	for i, got := range check.LeanRows("godiff-csv-writer", len(wants), &input) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean returned %q; Go returned %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean matched CSV writer output and errors on %d cases\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
