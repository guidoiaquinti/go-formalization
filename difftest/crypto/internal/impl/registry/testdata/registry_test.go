package impl

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type goLeanCommand struct {
	Op, Pkg, Name, Arg int
}
type goLeanRegistryFixture struct {
	Initial  [3]bool
	Commands []goLeanCommand
	Want     string
}

var goLeanDictionary = []string{"", "a", "b", "x/y", "\xff\x00", "é", "x", "base"}

func goLeanNameWire(v string) string {
	parts := make([]string, len(v))
	for i := range len(v) {
		parts[i] = strconv.Itoa(int(v[i]))
	}
	return "x" + strings.Join(parts, ",")
}

func goLeanNameList(values []string) string {
	if len(values) == 0 && values != nil {
		panic("non-nil empty registry response")
	}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = goLeanNameWire(v)
	}
	return strings.Join(parts, "/")
}

func goLeanRegistryWire(t *testing.T, toggles *[3]bool) string {
	t.Helper()
	var entries []string
	for _, entry := range allImplementations {
		cell := -1
		for i := range toggles {
			if entry.Toggle == &toggles[i] {
				cell = i
			}
		}
		if cell < 0 {
			t.Fatalf("unrecognized toggle pointer %+v", entry)
		}
		entries = append(entries, fmt.Sprintf("%s:%s:%t:%d", goLeanNameWire(entry.Package), goLeanNameWire(entry.Name), entry.Available, cell))
	}
	return fmt.Sprintf("%t,%t,%t;%s", toggles[0], toggles[1], toggles[2], strings.Join(entries, "/"))
}

func goLeanApply(c goLeanCommand, toggles *[3]bool) (result string) {
	defer func() {
		if p := recover(); p != nil {
			switch reason := p.(type) {
			case runtime.Error:
				if !strings.Contains(reason.Error(), "nil pointer dereference") {
					panic(p)
				}
				result = "panic:nil toggle"
			case string:
				result = "panic:" + reason
			default:
				panic(p)
			}
		}
	}()
	p, n := goLeanDictionary[c.Pkg], goLeanDictionary[c.Name]
	switch c.Op {
	case 0:
		var toggle *bool
		if c.Arg >= 0 {
			toggle = &toggles[c.Arg]
		}
		Register(p, n, toggle)
	case 1:
		return goLeanNameList(Packages())
	case 2:
		return goLeanNameList(List(p))
	case 3:
		return strconv.FormatBool(available(p, n))
	case 4:
		return strconv.FormatBool(Select(p, n))
	case 5:
		Reset(p)
	case 6:
		toggles[c.Arg] = c.Name != 0
	}
	return "ok"
}

func TestGoLeanImplementationRegistry(t *testing.T) {
	original := allImplementations
	defer func() { allImplementations = original }()
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_IMPL_REGISTRY"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var row goLeanRegistryFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		allImplementations = nil
		toggles := row.Initial
		var fields []string
		for _, c := range row.Commands {
			value := goLeanApply(c, &toggles)
			fields = append(fields, value+"#"+goLeanRegistryWire(t, &toggles))
		}
		if got := strings.Join(fields, "|"); got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
