package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const casesEnv = "GOLEAN_TEMPLATE_PARSE_CONTROL_NODES"

type profile struct {
	present, builder     bool
	tag, pos, line, tree int
	left, right, initial []byte
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func cases(seeds []uint64) []profile {
	var result []profile
	delimiters := [][2]string{{"", ""}, {"{{", "}}"}, {"[", ""}, {"", "]"}, {"\xff\x00", "\n\x80"}}
	for present := range 2 {
		for builder := range 2 {
			for _, tree := range []int{-1, 0, 1} {
				for _, fields := range [][3]int{{-1, math.MinInt, math.MaxInt}, {21, -1, 0}, {22, 1, -1}, {math.MaxInt, math.MaxInt, math.MinInt}} {
					for _, delim := range delimiters {
						result = append(result, profile{present != 0, builder != 0, fields[0], fields[1], fields[2],
							tree, []byte(delim[0]), []byte(delim[1]), []byte{0, '\n', 255}})
					}
				}
			}
		}
	}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		raw := func(limit int) []byte {
			result := make([]byte, random.IntN(limit))
			for i := range result {
				result[i] = byte(random.Uint32())
			}
			return result
		}
		for range 20000 {
			result = append(result, profile{
				random.IntN(8) != 0, random.IntN(8) != 0,
				int(random.Uint64()), int(random.Uint64()), int(random.Uint64()), random.IntN(3) - 1,
				raw(17), raw(17), raw(33),
			})
		}
	}
	return result
}

func byteList(data string) string {
	text := make([]string, len(data)+1)
	text[0] = "0"
	for i := range len(data) {
		text[i+1] = strconv.Itoa(int(data[i]))
	}
	return strings.Join(text, ",")
}

func expected(p profile, tag int, keyword string) string {
	if !p.present {
		return "panic|panic|panic|panic"
	}
	text, written := "panic", "panic"
	if p.tree != -1 {
		rendered := string(p.left) + keyword + string(p.right)
		text = byteList(rendered)
		if p.builder {
			written = byteList(string(p.initial) + rendered)
		}
	}
	return fmt.Sprintf("%s|%s|%d|%d,%d,%d,%d,true", text, written, p.tree, tag, p.pos, p.line, p.tree)
}

func compare() error {
	seeds := []uint64{17, 103, 2027}
	inputs := cases(seeds)
	var input, goCases strings.Builder
	expectedRows := make([]string, 0, len(inputs))
	for _, p := range inputs {
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d %d %d %d %d", bit(p.present), p.tag, p.pos,
			p.line, p.tree, bit(p.builder), len(p.left), len(p.right))
		for _, data := range [][]byte{p.left, p.right, p.initial} {
			for _, b := range data {
				fmt.Fprintf(&row, " %d", b)
			}
		}
		want := expected(p, 21, "break") + "|" + expected(p, 22, "continue")
		expectedRows = append(expectedRows, want)
		fmt.Fprintln(&input, row.String())
		fmt.Fprintf(&goCases, "%s;%s\n", row.String(), want)
	}
	dir, err := os.MkdirTemp("", "golean-template-parse-control-nodes-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, []byte(goCases.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/text/template/parse/control-nodes/testdata/control_nodes_test.go"
	if err := check.TestInPackage("text/template/parse", "TestGoLeanControlNodes", fixture); err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-text-template-parse-control-nodes", len(inputs), strings.NewReader(input.String())) {
		if want := expectedRows[i]; got != want {
			return fmt.Errorf("case %+v: Lean returned %q, want %q", inputs[i], got, want)
		}
	}
	fmt.Printf("text/template/parse: %s (%s/%s) and Lean agree on %d profiles per control node (PCG seeds %v, stream 0)\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, len(inputs), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
