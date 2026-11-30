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

type result struct{ value, errorText, remaining string }
type scanProbe struct {
	receiver *big.Int
	verb     rune
	result   result
}

func (p *scanProbe) Scan(state fmt.ScanState, _ rune) error {
	err := p.receiver.Scan(state, p.verb)
	var remaining strings.Builder
	for {
		r, _, readErr := state.ReadRune()
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
		remaining.WriteRune(r)
	}
	p.result = result{p.receiver.String(), message(err), remaining.String()}
	return nil
}

func message(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func wire(s string) string {
	cells := make([]string, len(s))
	for i := range s {
		cells[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(cells, ",")
}

func encode(rs [3]result) string {
	fields := []string{rs[0].value + ":" + wire(rs[0].errorText) + ":" + wire(rs[0].remaining)}
	for _, r := range rs[1:] {
		fields = append(fields, r.value+":"+wire(r.errorText))
	}
	return strings.Join(fields, "|")
}

func main() {
	cases := []struct {
		initial int64
		verb    rune
		input   string
		want    [3]result
	}{
		{-9, 'd', " -17z", [3]result{
			{"-17", "", "z"},
			{"0", `math/big: cannot unmarshal " -17z" into a *big.Int`, ""},
			{"0", `math/big: cannot unmarshal " -17z" into a *big.Int`, ""},
		}},
		{-9, 'x', "-0x_FFz", [3]result{
			{"0", "", "x_FFz"},
			{"-255", `math/big: cannot unmarshal "-0x_FFz" into a *big.Int`, ""},
			{"-255", `math/big: cannot unmarshal "-0x_FFz" into a *big.Int`, ""},
		}},
		{-9, 'v', "12__3", [3]result{
			{"-123", "'_' must separate successive digits", ""},
			{"-123", `math/big: cannot unmarshal "12__3" into a *big.Int`, ""},
			{"-123", `math/big: cannot unmarshal "12__3" into a *big.Int`, ""},
		}},
		{-9, 'q', "null", [3]result{
			{"-9", "Int.Scan: invalid verb", "null"},
			{"0", `math/big: cannot unmarshal "null" into a *big.Int`, ""},
			{"-9", "", ""},
		}},
		{9, 'd', "1\n", [3]result{
			{"1", "", "\n"},
			{"1", `math/big: cannot unmarshal "1\n" into a *big.Int`, ""},
			{"1", `math/big: cannot unmarshal "1\n" into a *big.Int`, ""},
		}},
	}
	var input strings.Builder
	observed := make([][3]result, len(cases))
	for i, c := range cases {
		p := scanProbe{receiver: big.NewInt(c.initial), verb: c.verb}
		if n, err := fmt.Fscan(strings.NewReader(c.input), &p); n != 1 || err != nil {
			log.Fatalf("row %d scan capture: %d, %v", i, n, err)
		}
		t, j := big.NewInt(c.initial), big.NewInt(c.initial)
		te, je := t.UnmarshalText([]byte(c.input)), j.UnmarshalJSON([]byte(c.input))
		observed[i] = [3]result{p.result, {t.String(), message(te), ""}, {j.String(), message(je), ""}}
		if observed[i] != c.want {
			log.Fatalf("row %d native got %#v, want %#v", i, observed[i], c.want)
		}
		fmt.Fprintf(&input, "%d %d", c.initial, c.verb)
		for k := range c.input {
			fmt.Fprintf(&input, " %d", c.input[k])
		}
		fmt.Fprintln(&input)
	}
	rows := check.LeanRows("godiff-math-big-int-read", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != encode(cases[i].want) {
			log.Fatalf("row %d Lean got %q, want %q", i, row, encode(cases[i].want))
		}
	}
	for _, m := range []struct {
		row, method int
		wrong       result
	}{
		{0, 0, result{"-17", "", ""}},
		{1, 0, result{"-255", "", "z"}},
		{2, 1, result{"-9", cases[2].want[1].errorText, ""}},
		{3, 2, cases[3].want[1]},
		{4, 1, result{"1", "", ""}},
	} {
		mutated := cases[m.row].want
		mutated[m.method] = m.wrong
		if observed[m.row] == mutated || rows[m.row] == encode(mutated) {
			log.Fatalf("accepted mutant of row %d method %d", m.row, m.method)
		}
	}
	log.Print("five fixed reader rows passed with native Go and Lean and rejected five wrong expectations")
}
