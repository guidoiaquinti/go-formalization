package jsontext

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

type stackPointerFixture struct {
	Operation, Where, Index, StackCap, NameCap, ByteCap, NamespaceCap int
	Stack                                                             []uint64
	Last                                                              uint64
	Ends                                                              []int
	Local, Remote                                                     []byte
	Want                                                              string
}

func stackPointerFormat[T ~int | ~byte](data []T) string {
	out := make([]string, 0, len(data))
	for _, n := range data {
		out = append(out, strconv.Itoa(int(n)))
	}
	return strings.Join(out, ",")
}

func stackPointerCap[T any](s []T) string {
	if s == nil {
		return "nil"
	}
	return strconv.Itoa(cap(s))
}

func stackPointerData(path []byte, s *state, remote []byte) string {
	return strings.Join([]string{stackPointerFormat(path), stackPointerFormat(s.Names.offsets),
		stackPointerFormat(s.Names.unquotedNames), stackPointerFormat(remote)}, "/")
}

func pointerIndex(f func(int) (Kind, int64), i int) (out string) {
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	k, n := f(i)
	return fmt.Sprintf("%d:%d", k, n)
}

func stackPointerTrace(c stackPointerFixture) (row string) {
	defer func() {
		if recover() != nil {
			row = "panic"
		}
	}()
	s := state{}
	if c.StackCap >= 0 {
		s.Tokens.Stack = make([]stateEntry, 0, c.StackCap)
		for _, word := range c.Stack {
			s.Tokens.Stack = append(s.Tokens.Stack, stateEntry(word))
		}
	}
	s.Tokens.Last = stateEntry(c.Last)
	if c.NameCap >= 0 {
		s.Names.offsets = append(make([]int, 0, c.NameCap), c.Ends...)
	}
	if c.ByteCap >= 0 {
		s.Names.unquotedNames = append(make([]byte, 0, c.ByteCap), c.Local...)
	}
	if c.NamespaceCap >= 0 {
		s.Namespaces = make(objectNamespaceStack, min(3, c.NamespaceCap), c.NamespaceCap)
	}
	buf := bytes.Clone(c.Remote)
	switch c.Operation {
	case 0:
		return stackPointerFormat(s.appendStackPointer([]byte{112, 0}, c.Where))
	case 1:
		e := &Encoder{s: encoderState{state: s, encodeBuffer: encodeBuffer{Buf: buf}}}
		return fmt.Sprintf("%d|%s|%s", e.StackDepth(), pointerIndex(e.StackIndex, c.Index),
			stackPointerData([]byte(e.StackPointer()), &e.s.state, e.s.Buf))
	case 2:
		d := &Decoder{s: decoderState{state: s, decodeBuffer: decodeBuffer{buf: buf}}}
		return fmt.Sprintf("%d|%s|%s", d.StackDepth(), pointerIndex(d.StackIndex, c.Index),
			stackPointerData([]byte(d.StackPointer()), &d.s.state, d.s.buf))
	case 3:
		e := &Encoder{s: encoderState{state: s, encodeBuffer: encodeBuffer{Buf: buf}}}
		return stackPointerData(e.s.AppendStackPointer([]byte{112, 0}, c.Where), &e.s.state, e.s.Buf)
	case 4:
		d := &Decoder{s: decoderState{state: s, decodeBuffer: decodeBuffer{buf: buf}}}
		return stackPointerData(d.s.AppendStackPointer([]byte{112, 0}, c.Where), &d.s.state, d.s.buf)
	default:
		s.reset()
		return fmt.Sprintf("%d:%d:%s|%s:%s:%s:%s|%d:%s", len(s.Tokens.Stack), s.Tokens.Last, stackPointerCap(s.Tokens.Stack),
			stackPointerFormat(s.Names.offsets), stackPointerFormat(s.Names.unquotedNames), stackPointerCap(s.Names.offsets),
			stackPointerCap(s.Names.unquotedNames), len(s.Namespaces), stackPointerCap(s.Namespaces))
	}
}

func liveStackPointers(t *testing.T) {
	t.Helper()
	var buffer bytes.Buffer
	e := NewEncoder(&buffer)
	d := NewDecoder(strings.NewReader(`{"a/~":[true,{"":false}]}`))
	tokens := []Token{BeginObject, String("a/~"), BeginArray, True, BeginObject, String(""), False, EndObject, EndArray, EndObject}
	want := []Pointer{"", "/a~1~0", "/a~1~0", "/a~1~0/0", "/a~1~0/1", "/a~1~0/1/", "/a~1~0/1/", "/a~1~0/1", "/a~1~0", ""}
	for i, token := range tokens {
		if err := e.WriteToken(token); err != nil {
			t.Fatal(err)
		}
		if _, err := d.ReadToken(); err != nil {
			t.Fatal(err)
		}
		if ep, dp := e.StackPointer(), d.StackPointer(); ep != want[i] || dp != want[i] {
			t.Fatalf("live step %d: encoder %q decoder %q want %q", i, ep, dp, want[i])
		}
	}
}

func TestGoLeanJSONStackPointers(t *testing.T) {
	liveStackPointers(t)
	f, err := os.Open(os.Getenv("GOLEAN_JSONTEXT_STACK_POINTER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []stackPointerFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := stackPointerTrace(c); got != c.Want {
			t.Fatalf("row %d op %d where %d index %d last %d stack %v ends %v: Go %q, Lean %q",
				i, c.Operation, c.Where, c.Index, c.Last, c.Stack, c.Ends, got, c.Want)
		}
	}
	t.Logf("%d stack pointer and reset observations agree", len(cases))
}
