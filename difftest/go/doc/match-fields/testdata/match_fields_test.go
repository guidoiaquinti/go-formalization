package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type matchFieldSample struct {
	name  string
	reply int
}

func observeMatchFields(fields *ast.FieldList, f Filter) (matched, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return matchFields(fields, f), false
}

func TestGoLeanMatchFields(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_MATCH_FIELDS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(input *[][]*matchFieldSample, callback bool) {
		t.Helper()
		var astList *ast.FieldList
		var ordered []*matchFieldSample
		var wire strings.Builder
		kind, callbackFlag := 0, 0
		if input != nil {
			kind = 1
		}
		if callback {
			callbackFlag = 1
		}
		fmt.Fprintf(&wire, "%d %d", kind, callbackFlag)
		if input != nil {
			astList = &ast.FieldList{List: make([]*ast.Field, len(*input))}
			for i, field := range *input {
				wire.WriteString(" -3")
				if field == nil {
					wire.WriteString(" -2")
					ordered = append(ordered, nil)
					continue
				}
				astList.List[i] = &ast.Field{Type: ast.NewIdent("Embedded"), Names: make([]*ast.Ident, len(field))}
				for j, name := range field {
					ordered = append(ordered, name)
					if name == nil {
						wire.WriteString(" -1")
						continue
					}
					astList.List[i].Names[j] = &ast.Ident{Name: name.name}
					fmt.Fprintf(&wire, " %d %d", name.reply, len(name.name))
					for k := range len(name.name) {
						fmt.Fprintf(&wire, " %d", name.name[k])
					}
				}
			}
		}

		want := "false"
		var expectedCalls []string
		for _, name := range ordered {
			if name == nil || !callback {
				want = "panic"
				break
			}
			expectedCalls = append(expectedCalls, name.name)
			if name.reply != 0 {
				if name.reply == 1 {
					want = "true"
				} else {
					want = "panic"
				}
				break
			}
		}

		var calls []string
		var filter Filter
		if callback {
			filter = func(name string) bool {
				i := len(calls)
				if i >= len(expectedCalls) {
					t.Fatalf("unexpected callback %d with name %q on %s", i, name, wire.String())
				}
				calls = append(calls, name)
				switch ordered[i].reply {
				case 1:
					return true
				case 2:
					panic("match callback stopped")
				}
				return false
			}
		}
		got, panicked := observeMatchFields(astList, filter)
		observation := strconv.FormatBool(got)
		if panicked {
			observation = "panic"
		}
		if observation != want || !slices.Equal(calls, expectedCalls) {
			t.Fatalf("profile %s: got %s calls %q, want %s calls %q", wire.String(), observation, calls, want, expectedCalls)
		}
		callWire := make([]string, len(expectedCalls))
		for i, name := range expectedCalls {
			raw := make([]string, len(name))
			for j := range len(name) {
				raw[j] = strconv.Itoa(int(name[j]))
			}
			callWire[i] = strconv.Itoa(len(raw)) + ":" + strings.Join(raw, ",")
		}
		fmt.Fprintf(out, "%s~%s@%s\n", wire.String(), want, strings.Join(callWire, "|"))
	}
	no := &matchFieldSample{"duplicate", 0}
	yes := &matchFieldSample{"duplicate", 1}
	stop := &matchFieldSample{"\xff\x00", 2}
	empty := &matchFieldSample{"", 0}
	emit(nil, false)
	emit(nil, true)
	emit(&[][]*matchFieldSample{}, false)
	emit(&[][]*matchFieldSample{{}, {}}, false)
	emit(&[][]*matchFieldSample{{}, {yes}}, false)
	emit(&[][]*matchFieldSample{nil, {yes}}, true)
	emit(&[][]*matchFieldSample{{nil, yes}}, true)
	emit(&[][]*matchFieldSample{{no, yes, nil}, nil}, true)
	emit(&[][]*matchFieldSample{{no}, {}, {yes}, nil}, true)
	emit(&[][]*matchFieldSample{{no}, {stop, yes}}, true)
	emit(&[][]*matchFieldSample{{empty, no}, {no}, {}}, true)
	emit(&[][]*matchFieldSample{{no, nil}, {yes}}, true)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			fields := make([][]*matchFieldSample, rng.IntN(7))
			for i := range fields {
				if rng.IntN(9) == 0 {
					continue
				}
				fields[i] = make([]*matchFieldSample, rng.IntN(5))
				for j := range fields[i] {
					if rng.IntN(12) == 0 {
						continue
					}
					name := make([]byte, rng.IntN(9))
					for k := range name {
						name[k] = byte(rng.Uint32())
					}
					reply := rng.IntN(6)
					if reply >= 3 {
						reply = 0
					}
					fields[i][j] = &matchFieldSample{string(name), reply}
				}
			}
			emit(&fields, rng.IntN(8) != 0)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
