package jsontext

import (
	"encoding/gob"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

type stackFixture struct {
	Operation, Index, Next, Capacity, Copies int
	Last, Fill                               uint64
	Stack                                    []uint64
	Want                                     string
}

func stackView(m stateMachine) string {
	var h uint64 = 14695981039346656037
	for _, e := range m.Stack {
		h = 1099511628211*h ^ uint64(e)
	}
	return fmt.Sprintf("%d:%d:%d", len(m.Stack), h, m.Last)
}

func stackStep(g func() error, m *stateMachine) string {
	var status string
	switch g() {
	case nil:
		status = "ok"
	case ErrNonStringName:
		status = "name"
	case errInvalidNamespace:
		status = "namespace"
	case errMaxDepth:
		status = "depth"
	case errMismatchDelim:
		status = "mismatch"
	case errMissingValue:
		status = "missing"
	default:
		status = "unexpected"
	}
	return status + "|" + stackView(*m)
}

func runStack(c stackFixture) (result string) {
	defer func() {
		if recover() != nil {
			result = "bounds"
			if c.Operation == 4 {
				result += "|" + stackView(stateMachine{Last: stateEntry(c.Last)})
			}
		}
	}()
	m := stateMachine{Last: stateEntry(c.Last)}
	if c.Capacity >= 0 {
		m.Stack = make([]stateEntry, 0, c.Capacity)
	}
	for _, w := range c.Stack {
		m.Stack = append(m.Stack, stateEntry(w))
	}
	for range c.Copies {
		m.Stack = append(m.Stack, stateEntry(c.Fill))
	}
	switch c.Operation {
	case 0:
		return stackStep(m.appendLiteral, &m)
	case 1:
		return stackStep(m.appendString, &m)
	case 2:
		return stackStep(m.appendNumber, &m)
	case 3:
		return stackStep(m.pushObject, &m)
	case 4:
		return stackStep(m.popObject, &m)
	case 5:
		return stackStep(m.pushArray, &m)
	case 6:
		return stackStep(m.popArray, &m)
	case 7:
		m.InvalidateDisabledNamespaces()
		return stackView(m)
	case 8:
		m.reset()
		capacity := "nil"
		if m.Stack != nil {
			capacity = strconv.Itoa(cap(m.Stack))
		}
		return stackView(m) + "|" + capacity
	case 9:
		e := m.index(c.Index)
		last := e == &m.Last
		if !last && e != &m.Stack[c.Index] {
			return "incorrect cell identity"
		}
		return fmt.Sprintf("%t:%d", last, *e)
	default:
		next := Kind(c.Next)
		d, count := m.DepthLength()
		delim := m.MayAppendDelim([]byte{0, 255}, next)
		parts := make([]string, 0, len(delim))
		for _, b := range delim {
			parts = append(parts, strconv.Itoa(int(b)))
		}
		s := state{Tokens: m}
		return fmt.Sprintf("%d|%d:%d|%d|%d|%s|%t", m.Depth(), d, count, m.NeedIndent(next), m.needDelim(next),
			strings.Join(parts, ","), s.needObjectValue())
	}
}

func TestGoLeanTokenStack(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSONTEXT_TOKEN_STACK"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []stackFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := runStack(c); got != c.Want {
			t.Fatalf("row %d op %d, last %d depth %d next %d index %d: Go %q, Lean %q", i, c.Operation, c.Last,
				len(c.Stack)+c.Copies, c.Next, c.Index, got, c.Want)
		}
	}
	t.Logf("%d JSON token stack observations agree", len(cases))
}
