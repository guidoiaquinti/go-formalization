package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type treeNode struct {
	Op, Flags, Min, Max, Cap int
	Runes                    []rune
	Children                 []int
	Name                     string
}

type treeFixture struct {
	X, Y    int
	Nodes   []treeNode
	Initial []string
	Want    string
}

func TestGoLeanTreeMetadata(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_TREE_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	namesWire := func(names []string) string {
		fields := make([]string, len(names))
		for i, s := range names {
			bytes := make([]string, len(s))
			for j := range bytes {
				bytes[j] = strconv.Itoa(int(s[j]))
			}
			fields[i] = strings.Join(bytes, ",")
		}
		return fmt.Sprintf("%d:%s", len(names), strings.Join(fields, ";"))
	}
	recoverKind := func(call func() string) (value string) {
		defer func() {
			if fail := recover(); fail != nil {
				message := fmt.Sprint(fail)
				switch {
				case strings.Contains(message, "index out of range"):
					value = "panic:bounds"
				case strings.Contains(message, "nil pointer dereference"):
					value = "panic:nil receiver"
				case strings.Contains(message, "makeslice: len out of range"):
					value = "panic:negative length"
				default:
					panic(fail)
				}
			}
		}()
		return call()
	}
	decoder := gob.NewDecoder(file)
	count := 0
	for {
		var row treeFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		count++
		nodes := make([]Regexp, len(row.Nodes))
		at := func(index int) *Regexp {
			if index < 0 {
				return nil
			}
			return &nodes[index]
		}
		for i, node := range row.Nodes {
			n := Regexp{Op: Op(node.Op), Flags: Flags(node.Flags), Min: node.Min, Max: node.Max, Cap: node.Cap, Rune: node.Runes, Name: node.Name}
			for _, child := range node.Children {
				n.Sub = append(n.Sub, at(child))
			}
			nodes[i] = n
		}
		x, y := at(row.X), at(row.Y)
		equal := recoverKind(func() string { return strconv.FormatBool(x.Equal(y)) })
		maximum := recoverKind(func() string { return strconv.Itoa(x.MaxCap()) })
		names := recoverKind(func() string { return namesWire(x.CapNames()) })
		status := recoverKind(func() string { x.capNames(row.Initial); return "" })
		fill := strings.TrimPrefix(status, "panic:") + ":" + namesWire(row.Initial)
		if got := strings.Join([]string{equal, maximum, names, fill}, "|"); got != row.Want {
			t.Fatalf("row %d %+v: Go %q; Lean %q", count, row, got, row.Want)
		}
	}
	if count == 0 {
		t.Fatal("no regexp tree metadata fixtures")
	}
	t.Logf("compared %d regexp tree metadata rows", count)
}
