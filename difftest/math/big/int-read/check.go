package main

import (
	"fmt"
	"io"
	"log"
	"math/big"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	initial int64
	verb    byte
	text    string
}

type observation struct {
	value, err, remaining string
}

func wire(s string) string {
	cells := make([]string, len(s))
	for i := range len(s) {
		cells[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(cells, ",")
}

func (o observation) encode() string {
	return o.value + ":" + wire(o.err)
}

type scanCall struct {
	value *big.Int
	verb  rune
	err   error
	tail  string
}

func (c *scanCall) Scan(state fmt.ScanState, _ rune) error {
	c.err = c.value.Scan(state, c.verb)
	var b strings.Builder
	for {
		r, _, err := state.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		b.WriteRune(r)
	}
	c.tail = b.String()
	return nil
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func native(c fixture) string {
	s := scanCall{value: big.NewInt(c.initial), verb: rune(c.verb)}
	if n, err := fmt.Fscan(strings.NewReader(c.text), &s); n != 1 || err != nil {
		log.Fatalf("could not capture Int.Scan for %+v: %d, %v", c, n, err)
	}
	t, j := big.NewInt(c.initial), big.NewInt(c.initial)
	te, je := t.UnmarshalText([]byte(c.text)), j.UnmarshalJSON([]byte(c.text))
	scan := observation{s.value.String(), errText(s.err), s.tail}
	text := observation{value: t.String(), err: errText(te)}
	json := observation{value: j.String(), err: errText(je)}
	return scan.encode() + ":" + wire(scan.remaining) + "|" + text.encode() + "|" + json.encode()
}

func prefix(initial int64, text string, base int) observation {
	initialText := strconv.FormatInt(initial, 10)
	if text == "" {
		return observation{value: initialText, err: "EOF"}
	}
	negative := text[0] == '-'
	if negative || text[0] == '+' {
		text = text[1:]
	}
	auto := base == 0
	legacy, marker := false, false
	if auto {
		base = 10
		if len(text) > 1 && text[0] == '0' {
			marker = true
			switch text[1] {
			case 'x', 'X':
				base = 16
			case 'o', 'O':
				base = 8
			case 'b', 'B':
				base = 2
			default:
				base = 8
				legacy = true
			}
			if legacy {
				text = text[1:]
			} else {
				text = text[2:]
			}
		}
	}
	const alphabet = "0123456789abcdef"
	allowed := alphabet[:base] + strings.ToUpper(alphabet[10:max(base, 10)])
	if auto {
		allowed += "_"
	}
	end := strings.IndexFunc(text, func(r rune) bool { return !strings.ContainsRune(allowed, r) })
	if end < 0 {
		end = len(text)
	}
	token := text[:end]
	digits := strings.ReplaceAll(token, "_", "")
	message := ""
	switch {
	case len(digits) == 0 && !legacy:
		message = "number has no digits"
	case strings.Contains(token, "__") || strings.HasSuffix(token, "_") || strings.HasPrefix(token, "_") && !marker:
		message = "'_' must separate successive digits"
	}
	magnitude := new(big.Int)
	place := big.NewInt(1)
	factor := big.NewInt(int64(base))
	digits = strings.ToLower(digits)
	for i := len(digits) - 1; i >= 0; i-- {
		d := int64(strings.IndexByte(alphabet, digits[i]))
		magnitude.Add(magnitude, new(big.Int).Mul(place, big.NewInt(d)))
		place.Mul(place, factor)
	}
	if message == "" && negative || message != "" && initial < 0 {
		magnitude.Neg(magnitude)
	}
	return observation{magnitude.String(), message, text[end:]}
}

func expected(c fixture) string {
	verbs := map[byte]int{'b': 2, 'o': 8, 'd': 10, 'x': 16, 'X': 16, 'v': 0, 's': 0}
	trimmed := strings.TrimLeft(c.text, " \t\n\v\f\r")
	s := observation{strconv.FormatInt(c.initial, 10), "Int.Scan: invalid verb", trimmed}
	if base, ok := verbs[c.verb]; ok {
		s = prefix(c.initial, trimmed, base)
	}
	t := prefix(c.initial, c.text, 0)
	if t.err != "" || t.remaining != "" {
		t.err = fmt.Sprintf("math/big: cannot unmarshal %s into a *big.Int", strconv.Quote(c.text))
	}
	j := t
	if c.text == "null" {
		j = observation{value: strconv.FormatInt(c.initial, 10)}
	}
	return s.encode() + ":" + wire(s.remaining) + "|" + t.encode() + "|" + j.encode()
}

func main() {
	verbs := []byte("bodxXsvfqp")
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		want := make([]string, len(rows))
		for i, c := range rows {
			want[i] = expected(c)
			if got := native(c); got != want[i] {
				log.Fatalf("%s row %d %+v: pinned Go gave %q, want %q", label, i, c, got, want[i])
			}
			fmt.Fprintf(&input, "%d %d", c.initial, c.verb)
			for j := range len(c.text) {
				fmt.Fprint(&input, " ", c.text[j])
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-math-big-int-read", len(rows), strings.NewReader(input.String())) {
			if got != want[i] {
				log.Fatalf("%s row %d %+v: Lean gave %q, want %q", label, i, rows[i], got, want[i])
			}
		}
		fmt.Printf("%s: %d pinned Go and Lean integer wrapper rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, verb := range verbs {
		for _, initial := range []int64{-41, 0, 93} {
			for _, text := range []string{"", " ", "\r\n\v\t12", "\f-0", "0", "+1", "-1", "12 3", "\t08", "08", "077!", "0x_FF", "-0x_FF", "0b101", "0o_77", "0x", "0x_", "0__9", "123_", "123__4", "123_4", "1e3", "1.2", "\"12\"", "-0", "null", "Null", " null", "null ", "false", "[]", "{}", "1\\2", "1\t", "10000000000000000000000000000000000000000"} {
				fixed = append(fixed, fixture{initial, verb, text})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			var s strings.Builder
			s.WriteString([]string{"", "", " ", "\r\n", "\t"}[r.Intn(5)])
			s.WriteString([]string{"", "", "-", "+", "0", "-0x", "0b", "0o"}[r.Intn(8)])
			const chars = "0123456789abcdefABCDEF_"
			for range r.Intn(64) {
				s.WriteByte(chars[r.Intn(len(chars))])
			}
			if i%3 == 0 {
				s.WriteString([]string{"!x", " 9", "\\", "\n", "\""}[r.Intn(5)])
			}
			if i%100 == 0 {
				s.Reset()
				s.WriteString("null")
			}
			rows[i] = fixture{int64(r.Uint64()), verbs[r.Intn(len(verbs))], s.String()}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
}
