package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type param struct {
	Kind string
	Name []byte
}

type node struct {
	Kind string
	Name []byte
	Args []param
}

type fixture struct {
	Nodes []node
	Panic bool
	Want  []byte
}

// expected peels the receiver spine from outside to inside. Stars precede
// the base, and collected generic suffixes are rendered inside to outside.
func expected(nodes []node) (name []byte, panicked bool) {
	stars := 0
	base := "BADRECV"
	var suffixes []string
spine:
	for _, n := range slices.Backward(nodes) {
		switch n.Kind {
		case "nilid", "nilstar", "nilindex", "nillist":
			return nil, true
		case "id":
			base = string(n.Name)
			break spine
		case "other", "paren":
			break spine
		case "star":
			stars++
		case "index", "list":
			if len(n.Args) == 0 {
				break spine
			}
			params := make([]string, len(n.Args))
			for i, arg := range n.Args {
				switch arg.Kind {
				case "nilid":
					return nil, true
				case "id":
					params[i] = string(arg.Name)
				default:
					params[i] = "BADPARAM"
				}
			}
			suffixes = append(suffixes, "["+strings.Join(params, ", ")+"]")
		default:
			panic("unknown receiver fixture")
		}
	}
	slices.Reverse(suffixes)
	return []byte(strings.Repeat("*", stars) + base + strings.Join(suffixes, "")), false
}

func wire(value []byte) string {
	parts := make([]string, len(value))
	for i, b := range value {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func compare() error {
	var cases []fixture
	var lean strings.Builder
	add := func(nodes []node) {
		name, panicked := expected(nodes)
		cases = append(cases, fixture{nodes, panicked, name})
		for i, n := range nodes {
			if i != 0 {
				lean.WriteByte(' ')
			}
			lean.WriteString(n.Kind)
			if n.Kind == "id" {
				lean.WriteByte(':')
				lean.WriteString(wire(n.Name))
			}
			for _, arg := range n.Args {
				lean.WriteByte(':')
				lean.WriteString(arg.Kind)
				if arg.Kind == "id" {
					lean.WriteByte('=')
					lean.WriteString(wire(arg.Name))
				}
			}
		}
		lean.WriteByte('\n')
	}
	t := node{Kind: "id", Name: []byte("T")}
	p := param{Kind: "id", Name: []byte("P")}
	q := param{Kind: "id", Name: []byte("Q")}
	for _, nodes := range [][]node{
		{t},
		{{Kind: "id"}},
		{{Kind: "other"}},
		{{Kind: "paren"}},
		{{Kind: "nilid"}},
		{{Kind: "nilstar"}},
		{{Kind: "nilindex"}},
		{{Kind: "nillist"}},
		{t, {Kind: "star"}},
		{t, {Kind: "index", Args: []param{p}}},
		{t, {Kind: "list", Args: []param{p}}},
		{t, {Kind: "list", Args: []param{p, q}}, {Kind: "star"}, {Kind: "index", Args: []param{{Kind: "other"}}}},
		{{Kind: "nilid"}, {Kind: "list"}},
		{t, {Kind: "index", Args: []param{{Kind: "nilid"}}}},
		{t, {Kind: "list", Args: []param{p, {Kind: "nilid"}}}},
		{{Kind: "other"}, {Kind: "index", Args: []param{p}}, {Kind: "star"}},
		{{Kind: "id", Name: []byte{'T', 0, 0xff}}, {Kind: "list", Args: []param{{Kind: "id", Name: []byte{0x80}}, {Kind: "id"}}}},
	} {
		add(nodes)
	}
	names := [][]byte{nil, []byte("T"), []byte("Type"), []byte("Δ"), []byte("Éclair"), []byte("[]"), {0, 255}, {0x80}}
	seeds := []uint64{17, 2718, 65537}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		randomName := func() []byte {
			if random.IntN(2) == 0 {
				return names[random.IntN(len(names))]
			}
			result := make([]byte, random.IntN(13))
			for i := range result {
				result[i] = byte(random.Uint32())
			}
			return result
		}
		parameters := func(count int) []param {
			result := make([]param, count)
			for i := range result {
				switch random.IntN(8) {
				case 0:
					result[i] = param{Kind: "nilid"}
				case 1, 2:
					result[i] = param{Kind: "other"}
				default:
					result[i] = param{Kind: "id", Name: randomName()}
				}
			}
			return result
		}
		for range 20000 {
			first := []string{"id", "id", "id", "id", "other", "nilid", "nilstar", "nilindex", "nillist"}[random.IntN(9)]
			nodes := []node{{Kind: first}}
			if first == "id" {
				nodes[0].Name = randomName()
			}
			for range random.IntN(8) {
				switch random.IntN(5) {
				case 0, 1:
					nodes = append(nodes, node{Kind: "star"})
				case 2:
					nodes = append(nodes, node{Kind: "index", Args: parameters(1)})
				default:
					nodes = append(nodes, node{Kind: "list", Args: parameters(random.IntN(6))})
				}
			}
			add(nodes)
		}
	}
	dir, err := os.MkdirTemp("", "golean-doc-recv-string-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases.json")
	rows, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, rows, 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_RECV_STRING_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/recv-string/testdata/recv_string_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanDocRecvString", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-recv-string", len(cases), strings.NewReader(lean.String())) {
		want := "x" + wire(cases[i].Want)
		if cases[i].Panic {
			want = "panic"
		}
		if got != want {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, want)
		}
	}
	fmt.Printf("go/doc.recvString: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(cases), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
