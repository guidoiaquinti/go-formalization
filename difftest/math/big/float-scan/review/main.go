package main

import (
	"fmt"
	"io"
	"log"
	"math/big"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type probe struct {
	receiver      *big.Float
	verb          rune
	message, rest string
}

func (p *probe) Scan(state fmt.ScanState, _ rune) error {
	if err := p.receiver.Scan(state, p.verb); err != nil {
		p.message = err.Error()
	}
	var tail strings.Builder
	for {
		ch, _, err := state.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		tail.WriteRune(ch)
	}
	p.rest = tail.String()
	return nil
}

type fixture struct {
	precision, mode             int
	verb                        rune
	input, state, message, tail string
}

func wire(input string) string {
	cells := make([]string, len(input))
	for i := range len(input) {
		cells[i] = strconv.Itoa(int(input[i]))
	}
	return strings.Join(cells, ",")
}

func main() {
	cases := []fixture{
		{3, 0, 'q', "\t-0x1.8p+1rest", "-6p-1:3:0:0", "", "rest"},
		{2, 0, 's', "0b111 x", "2p+2:2:0:1", "", " x"},
		{2, 2, 'f', "-0b111 x", "-3p+1:2:2:1", "", " x"},
		{0, 0, 'x', "1.0e+_2?", "0:0:0:0", "'_' must separate successive digits", "?"},
		{0, 0, 's', "-Inf!", "-0:0:0:0", "number has no digits", "Inf!"},
		{8, 0, 'q', "0x1e\x00", "240p-3:8:0:0", "", "\x00"},
	}
	var input strings.Builder
	var want []string
	for i, c := range cases {
		p := probe{receiver: new(big.Float).SetPrec(uint(c.precision)).SetMode(big.RoundingMode(c.mode)), verb: c.verb}
		if n, err := fmt.Fscan(strings.NewReader(c.input), &p); n != 1 || err != nil {
			log.Fatalf("row %d could not read scan state: %d %v", i, n, err)
		}
		out := p.receiver
		state := fmt.Sprintf("%s:%d:%d:%d", out.Text('b', 0), out.Prec(), out.Mode(), out.Acc())
		if state != c.state || p.message != c.message || p.rest != c.tail {
			log.Fatalf("row %d Go gave %q %q %q, want %q %q %q", i, state, p.message, p.rest, c.state, c.message, c.tail)
		}
		fmt.Fprint(&input, c.precision, " ", c.mode, " ", c.verb)
		for j := range len(c.input) {
			fmt.Fprint(&input, " ", c.input[j])
		}
		fmt.Fprintln(&input)
		want = append(want, c.state+"|"+wire(c.message)+"|"+wire(c.tail))
	}
	rows := check.LeanRows("godiff-math-big-float-scan", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != want[i] {
			log.Fatalf("row %d got %q, want %q", i, row, want[i])
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 2, ""}, {1, 0, "3p+1:2:0:-1"}, {2, 0, "-2p+2:2:2:-1"},
		{3, 1, ""}, {4, 0, "-Inf:0:0:0"}, {5, 2, ""},
	} {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.field, m.wrong)
		}
	}
	log.Print("six literal Float.Scan rows passed with Go and Lean, rejecting six wrong expectations")
}
