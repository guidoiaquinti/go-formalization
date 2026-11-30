package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

type printNode struct {
	Op, Flags, Min, Max int
	Name                string
	Runes               []rune
	Children            []int
}

type printFixture struct {
	Rune                                                                      rune
	Force, Root, Start, Last, Flags, WriteFlags, Map, InitialID, InitialFlags int
	Nodes                                                                     []printNode
	Want                                                                      string
}

func printBytes(s string) string {
	bytes := make([]string, 0, len(s))
	for i := range len(s) {
		bytes = append(bytes, strconv.Itoa(int(s[i])))
	}
	return strings.Join(bytes, ",")
}

func printMap(values map[*Regexp]printFlags, nodes []*Regexp) string {
	if values == nil {
		return "-"
	}
	fields := make([]string, 0, len(nodes))
	for _, node := range nodes {
		if f, ok := values[node]; ok {
			fields = append(fields, strconv.Itoa(int(f)))
		} else {
			fields = append(fields, "_")
		}
	}
	return strings.Join(fields, ",")
}

func escapeOracle(r rune, force bool) string {
	if unicode.IsPrint(r) {
		if force || strings.ContainsRune(`\.+*?()|[]{}^$`, r) {
			return "\\" + string(r)
		}
		return string(r)
	}
	short := map[rune]string{7: `\a`, 12: `\f`, 10: `\n`, 13: `\r`, 9: `\t`, 11: `\v`}
	if code, ok := short[r]; ok {
		return code
	}
	if r < 256 {
		return fmt.Sprintf(`\x%02x`, r)
	}
	return fmt.Sprintf(`\x{%x}`, r)
}

func checkPrint(t *testing.T, c printFixture) string {
	t.Helper()
	nodes := make([]*Regexp, 0, len(c.Nodes))
	for _, n := range c.Nodes {
		re := &Regexp{Op: Op(n.Op), Flags: Flags(n.Flags), Min: n.Min, Max: n.Max, Name: n.Name, Rune: n.Runes}
		for _, id := range n.Children {
			re.Sub = append(re.Sub, nodes[id])
		}
		nodes = append(nodes, re)
	}
	initialMap := func() map[*Regexp]printFlags {
		if c.Map == 0 {
			return nil
		}
		values := make(map[*Regexp]printFlags)
		if c.InitialID >= 0 {
			values[nodes[c.InitialID]] = printFlags(c.InitialFlags)
		}
		return values
	}

	var builder strings.Builder
	builder.WriteString("p:")
	escape(&builder, c.Rune, c.Force != 0)
	if oracle := "p:" + escapeOracle(c.Rune, c.Force != 0); builder.String() != oracle {
		t.Fatalf("escape for U+%04X got %q, want %q", c.Rune, builder.String(), oracle)
	}
	escaped := printBytes(builder.String())
	added := initialMap()
	addSpan(nodes[c.Start], nodes[c.Last], printFlags(c.Flags), &added)
	calculated := initialMap()
	must, cant := calcFlags(nodes[c.Root], &calculated)
	builder.Reset()
	builder.WriteString("p:")
	writeRegexp(&builder, nodes[c.Root], printFlags(c.WriteFlags), initialMap())
	return fmt.Sprintf("%s|%s|%d;%d;%s|%s|%s", escaped, printMap(added, nodes), must, cant, printMap(calculated, nodes),
		printBytes(builder.String()), printBytes(nodes[c.Root].String()))
}

func TestGoLeanRegexpPrint(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_PRINT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c printFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d print observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		got, want := strings.Split(checkPrint(t, c), "|"), strings.Split(c.Want, "|")
		c.Want = ""
		for part, actual := range got {
			if actual != want[part] {
				t.Fatalf("case %d operation %d %+v: Go got %q, Lean predicted %q", i, part, c, actual, want[part])
			}
		}
	}
}
