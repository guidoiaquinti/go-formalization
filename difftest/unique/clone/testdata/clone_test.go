package unique

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

type leanCloneNested struct {
	S string
}

type leanCloneRecord struct {
	A         string
	Arr       [2]leanCloneNested
	B         string
	Pointer   *string
	Interface any
	N         int
}

func TestGoLeanUniqueClone(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_UNIQUE_CLONE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, want, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing expected state", i)
		}
		var seed, a, b, selection int
		if _, err := fmt.Sscan(input, &seed, &a, &b, &selection); err != nil {
			t.Fatal(err)
		}
		data := make([]byte, 128)
		for j := range data {
			data[j] = byte(seed + 17*j)
		}
		backing := string(data)
		head, tail := backing[:a], backing[:b]
		source := leanCloneRecord{A: head, Arr: [2]leanCloneNested{{tail}, {head}}, B: tail,
			Pointer: &head, Interface: tail, N: seed}
		offsets := []uintptr{unsafe.Offsetof(source.A), unsafe.Offsetof(source.Arr),
			unsafe.Offsetof(source.Arr) + unsafe.Sizeof(source.Arr[0]), unsafe.Offsetof(source.B)}
		var sequence cloneSeq
		for j, offset := range offsets {
			if selection&(1<<j) != 0 {
				sequence.stringOffsets = append(sequence.stringOffsets, offset)
			}
		}
		out := clone(source, &sequence)
		old := [4]string{source.A, source.Arr[0].S, source.Arr[1].S, source.B}
		cloned := [4]string{out.A, out.Arr[0].S, out.Arr[1].S, out.B}
		fields := make([]string, 0, 11)
		var fresh [4]*byte
		for _, value := range cloned {
			fields = append(fields, fmt.Sprintf("%x", value))
		}
		for j, value := range cloned {
			changed := len(value) > 0 && unsafe.StringData(value) != unsafe.StringData(old[j])
			if changed {
				fresh[j] = unsafe.StringData(value)
				for k := 0; k < j; k++ {
					if fresh[j] == fresh[k] {
						t.Fatalf("case %d: cloned slots %d and %d share backing storage", i, j, k)
					}
				}
			}
			fields = append(fields, strconv.FormatBool(changed))
		}
		s, ok := out.Interface.(string)
		sameInterface := ok && s == tail && (len(s) == 0 || unsafe.StringData(s) == unsafe.StringData(tail))
		fields = append(fields, strconv.FormatBool(out.Pointer == source.Pointer),
			strconv.FormatBool(sameInterface), strconv.FormatBool(out.N == source.N))
		if got := strings.Join(fields, "|"); got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
