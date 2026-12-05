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
	start       xml.StartElement
	target      string
	replacement xml.Attr
	spare       int
	i, a        int
	value       byte
}

func showString(s string) string { return "x" + hex.EncodeToString([]byte(s)) }

func showName(n xml.Name) string { return showString(n.Space) + ":" + showString(n.Local) }

func showAttr(a xml.Attr) string { return showName(a.Name) + ":" + showString(a.Value) }

func showAttrs(attrs []xml.Attr) string {
	if attrs == nil {
		return "nil"
	}
	fields := []string{"some"}
	for _, attr := range attrs {
		fields = append(fields, showAttr(attr))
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

func (c testCase) byteViews(clone func([]byte) []byte) []string {
	first := c.byteInput()
	second := clone(first)
	initial := showBytes(second)
	if len(first) > 0 {
		first[c.i] = c.value
	}
	leftStarted := []string{showBytes(first), showBytes(second)}
	first = c.byteInput()
	second = clone(first)
	if len(second) > 0 {
		second[c.i] = c.value
	}
	return []string{initial, leftStarted[0], leftStarted[1], showBytes(first), showBytes(second)}
}

func (c testCase) elementInput() xml.StartElement {
	result := c.start
	if result.Attr != nil {
		result.Attr = make([]xml.Attr, len(c.start.Attr), len(c.start.Attr)+c.spare)
		copy(result.Attr, c.start.Attr)
	}
	return result
}

func (c testCase) attrViews() []string {
	first := c.elementInput()
	second := first.Copy()
	initial := showAttrs(second.Attr)
	if len(first.Attr) > 0 {
		first.Attr[c.a] = c.replacement
	}
	leftStarted := []string{showAttrs(first.Attr), showAttrs(second.Attr)}
	first = c.elementInput()
	second = first.Copy()
	if len(second.Attr) > 0 {
		second.Attr[c.a] = c.replacement
	}
	return []string{initial, leftStarted[0], leftStarted[1], showAttrs(first.Attr), showAttrs(second.Attr)}
}

func compare(c testCase, rows *strings.Builder, index int) string {
	base := showBytes(c.bytes)
	edited := c.byteInput()
	if len(edited) > 0 {
		edited[c.i] = c.value
	}
	altered := showBytes(edited)
	byteWant := []string{base, altered, base, base, altered}
	got := make([]string, 0, 23)
	want := make([]string, 0, 23)
	got = append(got, c.byteViews(func(b []byte) []byte { return xml.Comment(b).Copy() })...)
	want = append(want, byteWant...)
	got = append(got, c.byteViews(func(b []byte) []byte { return xml.Directive(b).Copy() })...)
	want = append(want, byteWant...)
	p := xml.ProcInst{Target: c.target, Inst: c.bytes}
	got = append(got, showString(p.Copy().Target))
	want = append(want, showString(c.target))
	got = append(got, c.byteViews(func(b []byte) []byte {
		p := xml.ProcInst{Target: c.target, Inst: b}
		return p.Copy().Inst
	})...)
	want = append(want, byteWant...)

	n := showName(c.start.Name)
	got = append(got, showName(c.start.End().Name), showName(c.start.Copy().Name))
	want = append(want, n, n)
	originalAttrs := showAttrs(c.start.Attr)
	initial := originalAttrs
	if c.start.Attr == nil {
		initial = "some"
	}
	changed := c.elementInput()
	if len(changed.Attr) > 0 {
		changed.Attr[c.a] = c.replacement
	}
	changedAttrs := showAttrs(changed.Attr)
	changedCopyAttrs := changedAttrs
	if changed.Attr == nil {
		changedCopyAttrs = "some"
	}
	got = append(got, c.attrViews()...)
	want = append(want, initial, changedAttrs, initial, originalAttrs, changedCopyAttrs)
	fmt.Fprintln(rows, c.i, c.value, base, showString(c.target), showString(c.start.Name.Space),
		showString(c.start.Name.Local), c.a, showAttr(c.replacement), originalAttrs)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		log.Fatalf("Go case %d %+v: got %q, want %q", index, c, got, want)
	}
	return strings.Join(want, " ")
}

func main() {
	attr := xml.Attr{Name: xml.Name{Space: "urn:α", Local: "a"}, Value: "\x00\xff"}
	newAttr := xml.Attr{Name: xml.Name{Space: "urn:b", Local: "b"}, Value: "changed"}
	cases := []testCase{
		{},
		{bytes: []byte{}, start: xml.StartElement{Attr: []xml.Attr{}}},
		{bytes: []byte{}, start: xml.StartElement{Attr: []xml.Attr{}}, spare: 8},
		{bytes: []byte{0}, value: 255, start: xml.StartElement{Attr: []xml.Attr{attr}}, replacement: newAttr},
		{bytes: []byte{0xff, 0x80, 0}, target: "x\xff", i: 2, value: 1, start: xml.StartElement{
			Name: xml.Name{Space: "urn:α", Local: "a"}, Attr: []xml.Attr{attr, newAttr, attr},
		}, a: 2, replacement: newAttr, spare: 4},
	}
	seeds := []int64{17, 2718, 65537}
	for sample, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		randomBytes := func(max int) []byte {
			data := make([]byte, rng.Intn(max+1))
			rng.Read(data)
			return data
		}
		randomName := func() xml.Name {
			return xml.Name{Space: string(randomBytes(8)), Local: string(randomBytes(8))}
		}
		for range 50000*(sample+1)/len(seeds) - 50000*sample/len(seeds) {
			c := testCase{bytes: randomBytes(32), target: string(randomBytes(12)), spare: rng.Intn(8)}
			c.start.Name = randomName()
			if len(c.bytes) > 0 {
				c.i = rng.Intn(len(c.bytes))
				c.value = c.bytes[c.i] ^ 1
			} else if rng.Intn(2) == 0 {
				c.bytes = nil
			}
			if rng.Intn(4) != 0 {
				c.start.Attr = make([]xml.Attr, rng.Intn(9))
				for i := range c.start.Attr {
					c.start.Attr[i] = xml.Attr{Name: randomName(), Value: string(randomBytes(12))}
				}
			}
			if len(c.start.Attr) > 0 {
				c.a = rng.Intn(len(c.start.Attr))
				c.replacement = xml.Attr{Name: randomName(), Value: c.start.Attr[c.a].Value + "\xff"}
			}
			cases = append(cases, c)
		}
	}
	var rows strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		wants[i] = compare(c, &rows, i)
	}
	for i, got := range check.LeanRows("godiff-xml-token-methods", len(cases), strings.NewReader(rows.String())) {
		if got != wants[i] {
			log.Fatalf("Lean case %d %+v: got %q, want %q", i, cases[i], got, wants[i])
		}
	}
	fmt.Printf("%d XML token cases agreed in Go and Lean across five methods (seeds %v)\n", len(cases), seeds)
}
