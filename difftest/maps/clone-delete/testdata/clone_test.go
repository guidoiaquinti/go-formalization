package maps

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanNamedMap map[int]int

func TestGoLeanPrivateClone(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAP_CLONE_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for row := 0; scanner.Scan(); row++ {
		fields := strings.Fields(scanner.Text())
		var source goLeanNamedMap
		if fields[0] == "1" {
			source = make(goLeanNamedMap)
		}
		for i := 2; i < len(fields); i += 2 {
			k, keyErr := strconv.Atoi(fields[i])
			v, valErr := strconv.Atoi(fields[i+1])
			if keyErr != nil || valErr != nil {
				t.Fatalf("row %d: invalid entry %s %s", row, fields[i], fields[i+1])
			}
			source[k] = v
		}
		copied, panicked := probeClone(source)
		if panicked != (source == nil) {
			t.Fatalf("row %d: panic=%t for nil=%t", row, panicked, source == nil)
		}
		if source == nil {
			continue
		}
		dst, ok := copied.(goLeanNamedMap)
		if !ok || dst == nil || !Equal(source, dst) {
			t.Fatalf("row %d: clone %T %v does not match %v", row, copied, copied, source)
		}
		dst[100] = 123
		if _, aliased := source[100]; aliased {
			t.Fatalf("row %d: clone mutated original storage", row)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

func probeClone(source goLeanNamedMap) (result any, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return clone(source), false
}
