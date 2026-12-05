package token

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTreeInsertion(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TREE_INSERTION"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		row, expected, _ := strings.Cut(scanner.Text(), "|")
		var op int
		var ids [3]int
		if _, err := fmt.Sscan(row, &op, &ids[0], &ids[1], &ids[2]); err != nil {
			t.Fatal(err)
		}
		if got := observeInsertion(t, op, ids); got != expected {
			t.Fatalf("case [%s]: got %q, want %q", row, got, expected)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

func observeInsertion(t *testing.T, op int, ids [3]int) string {
	files := [5]*File{nil, {base: 3}, {base: 6}, {base: 9}, {base: 6}}
	var tree tree
	call := func(action func()) (outcome string) {
		defer func() {
			if p := recover(); p != nil {
				switch text := fmt.Sprint(p); {
				case strings.Contains(text, " overlaps with file "):
					outcome = "overlap"
				case text == "unreachable according to current FileSet requirements":
					outcome = "occupied"
				default:
					t.Fatalf("unexpected panic: %v", p)
				}
			}
		}()
		action()
		return "ok"
	}
	outcome := "ok"
	for _, id := range ids {
		if id == 0 {
			continue
		}
		f := files[id]
		outcome = call(func() {
			if op == 0 {
				tree.add(f)
			} else if op == 1 {
				pos, parent := tree.locate(f.key())
				tree.set(f, pos, parent)
			} else {
				pos, parent := tree.locate(f.key())
				if *pos != nil {
					t.Fatal("duplicate ID in direct rebalance fixture")
				}
				x := &node{parent: parent, file: f, key: f.key(), height: -1}
				*pos = x
				tree.rebalanceUp(x)
			}
		})
		if outcome != "ok" {
			break
		}
	}
	idOf := func(x *node) int {
		if x == nil {
			return 0
		}
		for id, f := range files {
			if f == x.file {
				return id
			}
		}
		t.Fatal("unrecognized file pointer")
		return 0
	}
	var records []string
	var walk func(*node)
	walk = func(x *node) {
		if x == nil {
			return
		}
		walk(x.left)
		records = append(records, fmt.Sprintf("%d:%d,%d,%d,%d,%d", idOf(x), idOf(x.left), idOf(x.right), idOf(x.parent), x.height, x.balance))
		walk(x.right)
	}
	walk(tree.root)
	return fmt.Sprintf("%s %d [%s]", outcome, idOf(tree.root), strings.Join(records, ";"))
}
