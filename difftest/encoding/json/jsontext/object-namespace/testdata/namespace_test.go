package jsontext

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type namespaceFixture struct {
	Fields [11]int
	Data   []byte
	Want   string
}

func initNamespace(count, size, seed, mapped, offCap, bytesCap int) objectNamespace {
	var s objectNamespace
	if offCap >= 0 {
		s.endOffsets = make([]uint, 0, offCap)
	}
	if bytesCap >= 0 {
		s.allUnquotedNames = make([]byte, 0, bytesCap)
	}
	if mapped != 0 {
		s.mapNames = make(map[string]struct{})
	}
	for n := seed; n < seed+count; n++ {
		data := append([]byte(fmt.Sprintf("%d:", n)), bytes.Repeat([]byte{byte('a' + n%26)}, size)...)
		s.allUnquotedNames = append(s.allUnquotedNames, data...)
		s.endOffsets = append(s.endOffsets, uint(len(s.allUnquotedNames)))
		if s.mapNames != nil {
			s.mapNames[string(data)] = struct{}{}
		}
	}
	return s
}

const namespaceFNV uint64 = 14695981039346656037

func namespaceHash(h uint64, data []byte) uint64 {
	for _, b := range data {
		h = 1099511628211*h ^ uint64(b)
	}
	return h
}

func observeNamespace(s objectNamespace) string {
	h := namespaceFNV
	var start uint
	for _, end := range s.endOffsets {
		h = namespaceHash(h^uint64(end-start), s.allUnquotedNames[start:end])
		start = end
	}
	if start != uint(len(s.allUnquotedNames)) {
		return "noncontiguous namespace"
	}
	mapping := "-"
	if s.mapNames != nil {
		var digest uint64
		for k := range s.mapNames {
			digest ^= namespaceHash(namespaceFNV, []byte(k))
		}
		mapping = fmt.Sprintf("%d:%d", len(s.mapNames), digest)
	}
	return fmt.Sprintf("%d:%d:%s", len(s.endOffsets), h, mapping)
}

func observedCap[T any](s []T) string {
	if s == nil {
		return "nil"
	}
	return strconv.Itoa(cap(s))
}

func namespaceCaps(s objectNamespace) string {
	return observedCap(s.endOffsets) + ":" + observedCap(s.allUnquotedNames)
}

func namespaceBytes(data []byte) string {
	var out []string
	for _, b := range data {
		out = append(out, strconv.Itoa(int(b)))
	}
	return strings.Join(out, ",")
}

func observeNamespaceStack(s objectNamespaceStack) string {
	var out []string
	for _, n := range s {
		out = append(out, observeNamespace(n)+"@"+namespaceCaps(n))
	}
	return strings.Join(out, "/")
}

func namespaceRow(c namespaceFixture) (row string) {
	defer func() {
		if recover() != nil {
			row = "panic"
		}
	}()
	f := c.Fields
	op, index, count, size, seed, mapped := f[0], f[1], f[2], f[3], f[4], f[5]
	s := initNamespace(count, size, seed, mapped, f[6], f[7])
	inserted := func(ok bool) string { return fmt.Sprintf("%t|%s", ok, observeNamespace(s)) }
	switch op {
	case 0:
		s.reset()
		return observeNamespace(s) + "|" + namespaceCaps(s)
	case 1:
		return strconv.Itoa(s.length())
	case 2:
		return namespaceBytes(s.getUnquoted(index))
	case 3:
		return namespaceBytes(s.lastUnquoted())
	case 4:
		return inserted(s.insert(c.Data, f[10] != 0))
	case 5:
		return inserted(s.insertQuoted(c.Data, f[10] != 0))
	case 6:
		return inserted(s.InsertUnquoted(c.Data))
	case 7:
		s.removeLast()
		return observeNamespace(s)
	}
	depth, capacity := f[8], f[9]
	var stack objectNamespaceStack
	if capacity >= 0 {
		stack = make(objectNamespaceStack, capacity)
		for i := 0; i <= depth && i < capacity; i++ {
			stack[i] = initNamespace(count, size, seed+i, mapped, f[6], f[7])
		}
		stack = stack[:depth]
	}
	switch op {
	case 8:
		stack.reset()
		row := observeNamespaceStack(stack) + "|" + observedCap(stack)
		stack.push()
		return row + "|" + observeNamespaceStack(stack)
	case 9:
		stack.push()
		return observeNamespaceStack(stack)
	case 10:
		p := stack.Last()
		if p != &stack[len(stack)-1] {
			return "changed namespace identity"
		}
		return observeNamespace(*p) + "@" + namespaceCaps(*p)
	default:
		stack.pop()
		row := observeNamespaceStack(stack)
		stack.push()
		return row + "|" + observeNamespaceStack(stack)
	}
}

func TestGoLeanObjectNamespace(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSONTEXT_NAMESPACE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	i := 0
	for {
		var c namespaceFixture
		if err := dec.Decode(&c); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if got := namespaceRow(c); got != c.Want {
			t.Fatalf("row %d %v data %q: Go %q, Lean %q", i, c.Fields, c.Data, got, c.Want)
		}
		i++
	}
	t.Logf("%d object namespace observations agree", i)
}
