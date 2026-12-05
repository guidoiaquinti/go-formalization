package main

import (
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	bytes       []byte
	element     xml.StartElement
	target      string
	replacement xml.Attr
	spare, i, a int
	value       byte
}

func showString(s string) string { return "x" + hex.EncodeToString([]byte(s)) }

func showName(n xml.Name) string { return showString(n.Space) + ":" + showString(n.Local) }

func showAttrs(attrs []xml.Attr) string {
	if attrs == nil {
		return "nil"
	}
	fields := []string{"some"}
	for _, attr := range attrs {
		fields = append(fields, showName(attr.Name)+":"+showString(attr.Value))
	}
	return strings.Join(fields, ",")
}

func showBytes(data []byte) string {
	if data == nil {
		return "nil"
	}
	fields := []string{"some"}
	for _, b := range data {
		fields = append(fields, strconv.Itoa(int(b)))
	}
	return strings.Join(fields, ",")
}

func (c testCase) byteInput() []byte {
	if c.bytes == nil {
		return nil
	}
	out := make([]byte, len(c.bytes), len(c.bytes)+c.spare)
	copy(out, c.bytes)
	return out
}

func (c testCase) observeBytes(clone func([]byte) (string, []byte)) []string {
	first := c.byteInput()
	tag, second := clone(first)
	initial := tag + ":" + showBytes(second)
	if len(first) > 0 {
		first[c.i] = c.value
	}
	afterInputWrite := showBytes(second)
	first = c.byteInput()
	_, second = clone(first)
	if len(second) > 0 {
		second[c.i] = c.value
	}
	return []string{initial, afterInputWrite, showBytes(first)}
}

func copySlice[T ~[]byte](tag string) func([]byte) (string, []byte) {
	return func(data []byte) (string, []byte) {
		res, ok := xml.CopyToken(T(data)).(T)
		if !ok {
			log.Fatalf("CopyToken changed the dynamic type of %s", tag)
		}
		return tag, res
	}
}

func (c testCase) elementInput() xml.StartElement {
	result := c.element
	if result.Attr != nil {
		result.Attr = make([]xml.Attr, len(c.element.Attr), len(c.element.Attr)+c.spare)
		copy(result.Attr, c.element.Attr)
	}
	return result
}

func copyElement(input xml.StartElement) xml.StartElement {
	out, ok := xml.CopyToken(input).(xml.StartElement)
	if !ok {
		log.Fatal("CopyToken changed the StartElement dynamic type")
	}
	return out
}

func (c testCase) observeAttrs() []string {
	first := c.elementInput()
	second := copyElement(first)
	initial := "start:" + showName(second.Name) + ":" + showAttrs(second.Attr)
	if len(first.Attr) > 0 {
		first.Attr[c.a] = c.replacement
	}
	afterInputWrite := showAttrs(second.Attr)
	first = c.elementInput()
	second = copyElement(first)
	if len(second.Attr) > 0 {
		second.Attr[c.a] = c.replacement
	}
	return []string{initial, afterInputWrite, showAttrs(first.Attr)}
}

type customSlice []byte

func checkDefault(c testCase, nonce int) string {
	charData := xml.CharData(c.bytes)
	comment := xml.Comment(c.bytes)
	directive := xml.Directive(c.bytes)
	instruction := xml.ProcInst{Target: c.target, Inst: c.bytes}
	end := xml.EndElement{Name: c.element.Name}
	for _, v := range []any{nil, nonce, c.target, end, &end, &charData, &comment, &directive,
		&instruction, &c.element, (*xml.CharData)(nil), (*xml.Comment)(nil), (*xml.Directive)(nil),
		(*xml.ProcInst)(nil), (*xml.StartElement)(nil), (*xml.EndElement)(nil)} {
		if got := xml.CopyToken(v); got != v {
			log.Fatalf("default case %T changed value or reference identity", v)
		}
	}

	raw := []byte{c.value}
	named := customSlice{c.value}
	m := map[int]int{nonce: nonce}
	s, ok := xml.CopyToken(raw).([]byte)
	if !ok || len(s) != 1 || s[0] != c.value {
		log.Fatal("default case changed []byte")
	}
	n, ok := xml.CopyToken(named).(customSlice)
	if !ok || len(n) != 1 || n[0] != c.value {
		log.Fatal("default case changed a distinct named slice")
	}
	dict, ok := xml.CopyToken(m).(map[int]int)
	if !ok || dict[nonce] != nonce {
		log.Fatal("default case changed a map")
	}
	s[0] ^= 1
	n[0] ^= 2
	dict[nonce]++
	if raw[0] != c.value^1 || named[0] != c.value^2 || m[nonce] != nonce+1 {
		log.Fatal("default case changed backing storage")
	}
	return strconv.Itoa(nonce)
}

func compare(c testCase, rows *strings.Builder, nonce int) string {
	base := showBytes(c.bytes)
	got, want := []string{}, []string{}
	for _, observation := range []struct {
		tag   string
		clone func([]byte) (string, []byte)
	}{
		{"char", copySlice[xml.CharData]("char")},
		{"comment", copySlice[xml.Comment]("comment")},
		{"directive", copySlice[xml.Directive]("directive")},
		{"proc:" + showString(c.target), func(data []byte) (string, []byte) {
			p, ok := xml.CopyToken(xml.ProcInst{Target: c.target, Inst: data}).(xml.ProcInst)
			if !ok {
				log.Fatal("CopyToken changed the ProcInst dynamic type")
			}
			return "proc:" + showString(p.Target), p.Inst
		}},
	} {
		got = append(got, c.observeBytes(observation.clone)...)
		want = append(want, observation.tag+":"+base, base, base)
	}

	got = append(got, c.observeAttrs()...)
	attrs := showAttrs(c.element.Attr)
	copied := attrs
	attrKind := "some"
	if c.element.Attr == nil {
		copied, attrKind = "some", "nil"
	}
	want = append(want, "start:"+showName(c.element.Name)+":"+copied, copied, attrs)
	got = append(got, "other:"+checkDefault(c, nonce))
	want = append(want, "other:"+strconv.Itoa(nonce))
	fmt.Fprint(rows, c.i, " ", c.value, " ", base, " ", showString(c.element.Name.Space), " ",
		showString(c.element.Name.Local), " ", showString(c.target), " ", attrKind, " ", c.a, " ", nonce)
	for _, attr := range c.element.Attr {
		fmt.Fprint(rows, " ", showString(attr.Name.Local))
	}
	fmt.Fprintln(rows)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		log.Fatalf("Go case %d %+v: got %q, want %q", nonce, c, got, want)
	}
	return strings.Join(want, " ")
}

func profile(data []byte, attrs []string, name xml.Name, target string, spare, i, a int) testCase {
	c := testCase{bytes: data, element: xml.StartElement{Name: name}, target: target, spare: spare, i: i, a: a}
	if len(data) > 0 {
		c.value = data[i] ^ 1
	}
	if attrs != nil {
		c.element.Attr = make([]xml.Attr, len(attrs))
		for i, local := range attrs {
			c.element.Attr[i] = xml.Attr{Name: xml.Name{Space: name.Local, Local: local}, Value: target}
		}
	}
	c.replacement = xml.Attr{Name: xml.Name{Space: name.Space, Local: target}, Value: name.Local}
	return c
}

func main() {
	name := xml.Name{Space: "urn:α", Local: "token"}
	cases := []testCase{
		profile(nil, nil, xml.Name{}, "", 0, 0, 0),
		profile([]byte{}, nil, name, "", 0, 0, 0),
		profile(nil, []string{}, name, "\xff", 8, 0, 0),
		profile([]byte{}, []string{}, name, "", 8, 0, 0),
		profile([]byte{0}, []string{"a"}, name, "\x00", 0, 0, 0),
		profile([]byte{0xff, 0x80, 0}, []string{"a", "b", "a"}, name, "\xff", 4, 2, 2),
	}
	seeds := []int64{17, 2718, 65537}
	for sample, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		randomBytes := func(max int) []byte {
			data := make([]byte, rng.Intn(max+1))
			rng.Read(data)
			return data
		}
		for range 50000*(sample+1)/len(seeds) - 50000*sample/len(seeds) {
			data, i, a := randomBytes(24), 0, 0
			if len(data) > 0 {
				i = rng.Intn(len(data))
			} else if rng.Intn(2) == 0 {
				data = nil
			}
			var attrs []string
			if rng.Intn(4) != 0 {
				attrs = make([]string, rng.Intn(7))
				for j := range attrs {
					attrs[j] = string(randomBytes(8))
				}
				if len(attrs) > 0 {
					a = rng.Intn(len(attrs))
				}
			}
			name := xml.Name{Space: string(randomBytes(8)), Local: string(randomBytes(8))}
			target := string(randomBytes(8))
			if len(attrs) > 0 && name.Space == name.Local && target == attrs[a] && name.Local == target {
				target += "\xff"
			}
			cases = append(cases, profile(data, attrs, name, target, rng.Intn(8), i, a))
		}
	}
	var rows strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		wants[i] = compare(c, &rows, i)
	}
	for i, got := range check.LeanRows("godiff-xml-copy-token", len(cases), strings.NewReader(rows.String())) {
		if got != wants[i] {
			log.Fatalf("Lean case %d %+v: got %q, want %q", i, cases[i], got, wants[i])
		}
	}
	fmt.Printf("%d XML CopyToken profiles agreed in Go and Lean (seeds %v)\n", len(cases), seeds)
}
