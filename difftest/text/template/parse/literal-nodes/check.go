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

const casesEnv = "GOLEAN_TEMPLATE_PARSE_LITERAL_NODES"

type literalCase struct {
	present, builder    bool
	nodeType, pos, tree int
	initial             []byte
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func cases(seeds []uint64) []literalCase {
	var result []literalCase
	for present := range 2 {
		for builder := range 2 {
			for _, tree := range []int{-1, 0, 1} {
				for _, pos := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
					for _, nodeType := range []int{-1, 5, 12, 22} {
						result = append(result, literalCase{present != 0, builder != 0,
							nodeType, pos, tree, []byte{0, '\n', 255}})
					}
				}
			}
		}
	}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			initial := make([]byte, random.IntN(33))
			for i := range initial {
				initial[i] = byte(random.Uint32())
			}
			result = append(result, literalCase{
				random.IntN(8) != 0, random.IntN(8) != 0,
				int(random.Uint64()), int(random.Uint64()), random.IntN(3) - 1, initial,
			})
		}
	}
	return result
}

func byteList(data []byte) string {
	text := make([]string, len(data))
	for i, b := range data {
		text[i] = strconv.Itoa(int(b))
	}
	return strings.Join(text, ",")
}

func expected(c literalCase, tag int, text string) string {
	written := "panic"
	if c.builder {
		written = byteList(c.initial)
		if len(c.initial) != 0 {
			written += ","
		}
		written += byteList([]byte(text))
	}
	if !c.present {
		return fmt.Sprintf("%d|%s|%s|panic|panic", tag, text, written)
	}
	return fmt.Sprintf("%d|%s|%s|%d|%d,%d,%d,true", tag, text, written, c.tree, tag, c.pos, c.tree)
}

func compare() error {
	seeds := []uint64{17, 103, 2027}
	inputs := cases(seeds)
	var input, goCases strings.Builder
	expectedRows := make([]string, 0, len(inputs))
	for _, c := range inputs {
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d %d", bit(c.present), c.nodeType, c.pos, c.tree, bit(c.builder))
		for _, b := range c.initial {
			fmt.Fprintf(&row, " %d", b)
		}
		want := expected(c, 5, ".") + "|" + expected(c, 12, "nil")
		expectedRows = append(expectedRows, want)
		fmt.Fprintln(&input, row.String())
		fmt.Fprintf(&goCases, "%s;%s\n", row.String(), want)
	}
	dir, err := os.MkdirTemp("", "golean-template-parse-literal-nodes-")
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
	const fixture = "difftest/text/template/parse/literal-nodes/testdata/literal_nodes_test.go"
	if err := check.TestInPackage("text/template/parse", "TestGoLeanLiteralNodes", fixture); err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-text-template-parse-literal-nodes", len(inputs), strings.NewReader(input.String())) {
		if want := expectedRows[i]; got != want {
			return fmt.Errorf("case %+v: Lean returned %q, want %q", inputs[i], got, want)
		}
	}
	fmt.Printf("text/template/parse: %s (%s/%s) and Lean agree on %d profiles per literal node (PCG seeds %v, stream 0)\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, len(inputs), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
