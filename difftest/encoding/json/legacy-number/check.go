package main

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"regexp"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Op, Flags, Context int
	Data               []byte
}

func formatBytes(b []byte) string {
	parts := make([]string, 0, len(b))
	for _, c := range b {
		parts = append(parts, strconv.Itoa(int(c)))
	}
	return strings.Join(parts, ",")
}

func numError(err error) string {
	if err == nil {
		return "none"
	}
	var n *strconv.NumError
	if !errors.As(err, &n) {
		log.Fatalf("unexpected numeric error %T %v", err, err)
	}
	var kind string
	switch n.Err {
	case strconv.ErrSyntax:
		kind = "syntax"
	case strconv.ErrRange:
		kind = "range"
	default:
		kind = "other"
	}
	return fmt.Sprintf("%s:%s:%s", kind, n.Func, formatBytes([]byte(n.Num)))
}

func (c fixture) booleans() (bool, bool) {
	return c.Flags%2 != 0, c.Flags >= 2
}

var numberGrammar = regexp.MustCompile(`^-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?$`)

func (c fixture) marshal() string {
	stringify, _ := c.booleans()
	var buf bytes.Buffer
	enc := jsontext.NewEncoder(&buf, jsonv2.StringifyNumbers(stringify))
	if c.Context != 0 {
		must(enc.WriteToken(jsontext.BeginObject))
	}
	if c.Context == 2 {
		must(enc.WriteToken(jsontext.String("key")))
	}
	err := json.Number(c.Data).MarshalJSONTo(enc)
	outside := c.Data
	if len(outside) == 0 {
		outside = []byte{'0'}
	}
	if numberGrammar.Match(outside) != (err == nil) {
		log.Fatalf("JSON number grammar discrepancy for %q: %v", c.Data, err)
	}
	if err != nil {
		if !errors.Is(err, strconv.ErrSyntax) {
			log.Fatalf("unexpected marshal error %v", err)
		}
		if c.Context == 0 && buf.Len() != 0 {
			log.Fatalf("failed marshal wrote %q", buf.Bytes())
		}
		if c.Context != 0 {
			_, index := enc.StackIndex(enc.StackDepth())
			if index != int64(c.Context-1) {
				log.Fatalf("failed marshal changed object index to %d", index)
			}
		}
		return "error|" + formatBytes([]byte(err.Error()))
	}
	if c.Context == 1 {
		must(enc.WriteToken(jsontext.Null))
	}
	if c.Context != 0 {
		must(enc.WriteToken(jsontext.EndObject))
	}
	out := bytes.TrimSuffix(buf.Bytes(), []byte{'\n'})
	switch c.Context {
	case 1:
		out = bytes.TrimSuffix(bytes.TrimPrefix(out, []byte{'{'}), []byte(":null}"))
	case 2:
		out = bytes.TrimSuffix(bytes.TrimPrefix(out, []byte(`{"key":`)), []byte{'}'})
	}
	return "ok|" + formatBytes(out)
}

func (c fixture) unmarshal() string {
	stringify, legacy := c.booleans()
	input := c.Data
	if c.Context == 1 {
		input = append(append([]byte{'{'}, c.Data...), []byte(":null}")...)
	} else if c.Context == 2 {
		input = append(append([]byte(`{"key":`), c.Data...), '}')
	}
	dec := jsontext.NewDecoder(bytes.NewReader(input), jsonv2.StringifyNumbers(stringify), json.MergeWithLegacySemantics(legacy), jsontext.AllowInvalidUTF8(true))
	if c.Context != 0 {
		if tok, err := dec.ReadToken(); err != nil || tok.Kind() != '{' {
			log.Fatalf("setup object: %v %v", tok, err)
		}
		if c.Context == 2 {
			if tok, err := dec.ReadToken(); err != nil || tok.Kind() != '"' {
				log.Fatalf("setup key: %v %v", tok, err)
			}
		}
	}
	before := dec.InputOffset()
	n := json.Number("11")
	err := n.UnmarshalJSONFrom(dec)
	if c.Op != 3 && dec.InputOffset()-before != int64(len(c.Data)+boolInt(c.Context == 2)) {
		log.Fatalf("input offset after %q in context %d: before %d, after %d", c.Data, c.Context, before, dec.InputOffset())
	}
	if err == nil {
		return "ok|" + formatBytes([]byte(n))
	}
	var semantic *jsonv2.SemanticError
	if errors.As(err, &semantic) {
		if semantic.GoType.String() != "json.Number" {
			log.Fatalf("unexpected semantic error Go type %v", semantic.GoType)
		}
		return fmt.Sprintf("semantic|%d|%s|%t|%s", semantic.JSONKind, formatBytes(semantic.JSONValue),
			errors.Is(semantic.Err, strconv.ErrSyntax), formatBytes([]byte(n)))
	}
	if err != io.EOF {
		log.Fatalf("unexpected decoder error %v", err)
	}
	return "read|" + formatBytes([]byte(err.Error())) + "|" + formatBytes([]byte(n))
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (c fixture) native() string {
	switch c.Op {
	case 0:
		n := json.Number(c.Data)
		f, fe := n.Float64()
		i, ie := n.Int64()
		return fmt.Sprintf("%d|%s|%d|%s", math.Float64bits(f), numError(fe), i, numError(ie))
	case 1:
		return c.marshal()
	default:
		return c.unmarshal()
	}
}

func main() {
	var cases []fixture
	fields := []string{"", "0", "-0", "+1", "-1", "012", "4e", "1.", "2.e+2", "3.10", "8E+09", "8e-0090", "1_2.3_4",
		"NaN", "-Infinity", "+iNf", "0x1p-1", "0x1.p-1074", "1e99999999", "-1e99999999", "-1e-99999999",
		"9223372036854775807", "9223372036854775808", "-9223372036854775808", "-9223372036854775809",
		"4.9406564584124654e-324", "\x00", "\xff", "一"}
	values := []string{"0", "-0", "-1", "7", "1e+90", "1E-04", "1.2300", "null", "false", "true", "[]", "{}",
		"[1,2]", `{"number":null}`, `"-1"`, `"\u0031"`, `"\u002d2e\u0034"`, `"9223372036854775809"`,
		`"😀"`, `"\uD800"`, `"NaN"`, `"01"`, `"2_3"`, `""`}
	for _, field := range fields {
		cases = append(cases, fixture{Data: []byte(field)})
		for options := range 4 {
			for context := range 3 {
				cases = append(cases, fixture{Op: 1, Flags: options, Context: context, Data: []byte(field)})
			}
		}
	}
	for options := range 4 {
		for _, value := range values {
			for context := range 3 {
				if context == 1 && value[0] != '"' {
					continue
				}
				cases = append(cases, fixture{Op: 2, Flags: options, Context: context, Data: []byte(value)})
			}
		}
		cases = append(cases, fixture{Op: 3, Flags: options}, fixture{Op: 3, Flags: options, Data: []byte(" \t\r\n")})
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{Op: i % 4, Flags: r.Intn(4), Context: r.Intn(3)}
			if c.Op >= 2 {
				c.Op = 2
				value := values[r.Intn(len(values))]
				if i%3 == 0 {
					value = strconv.FormatInt(r.Int63(), 10) + "e" + strconv.Itoa(r.Intn(2200)-1100)
				}
				if c.Context == 1 || i%5 == 0 {
					if value[0] != '"' {
						raw, err := json.Marshal(value)
						must(err)
						value = string(raw)
					}
				}
				c.Data = []byte(value)
			} else {
				switch i % 7 {
				case 0:
					c.Data = strconv.AppendFloat(nil, math.Float64frombits(r.Uint64()), 'g', -1, 64)
				case 1:
					c.Data = strconv.AppendInt(nil, int64(r.Uint64()), 10)
				case 2:
					c.Data = []byte(fmt.Sprintf("%x", r.Uint64()))
				case 3:
					c.Data = make([]byte, r.Intn(40))
					r.Read(c.Data)
				default:
					c.Data = []byte(fields[r.Intn(len(fields))])
				}
			}
			cases = append(cases, c)
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d %d", c.Op, c.Flags, c.Context)
		for _, b := range c.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
	}
	for i, row := range check.LeanRows("godiff-json-legacy-number", len(cases), &input) {
		c := cases[i]
		if got := c.native(); got != row {
			log.Fatalf("row %d op %d options %d context %d input %q: Go %q, Lean %q", i, c.Op, c.Flags, c.Context, c.Data, got, row)
		}
	}
	fmt.Printf("%d legacy Number observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
