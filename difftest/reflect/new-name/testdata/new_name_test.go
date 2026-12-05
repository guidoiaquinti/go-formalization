package reflect_test

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanNewName(t *testing.T) {
	var rows strings.Builder
	emit := func(name, tag string, exported, embedded bool) {
		t.Helper()
		raw, fresh := reflect.GoLeanNewName(name, tag, exported, embedded)
		prefix := byte(0)
		e, m := 0, 0
		if exported {
			prefix |= 1
			e = 1
		}
		if tag != "" {
			prefix |= 2
		}
		if embedded {
			prefix |= 8
			m = 1
		}
		want := binary.AppendUvarint([]byte{prefix}, uint64(len(name)))
		want = append(want, name...)
		if tag != "" {
			want = binary.AppendUvarint(want, uint64(len(tag)))
			want = append(want, tag...)
		}
		if !fresh || !slices.Equal(raw, want) {
			t.Fatalf("lengths %d,%d flags %d: name encoding mismatch; fresh=%t", len(name), len(tag), prefix, fresh)
		}
		fmt.Fprintf(&rows, "%d %d %d", e, m, len(name))
		for i := range len(name) {
			fmt.Fprintf(&rows, " %d", name[i])
		}
		for i := range len(tag) {
			fmt.Fprintf(&rows, " %d", tag[i])
		}
		values := make([]string, len(raw))
		for i, b := range raw {
			values[i] = strconv.Itoa(int(b))
		}
		fmt.Fprintf(&rows, "|%s\n", strings.Join(values, ","))
	}
	for _, name := range []string{"", "_", "Name", "名前", "A\x00B", "\xff", strings.Repeat("x", 127), strings.Repeat("x", 128)} {
		for _, tag := range []string{"", `json:"名"`, "\x00\xff", strings.Repeat("t", 127), strings.Repeat("t", 128)} {
			for _, e := range []bool{false, true} {
				for _, m := range []bool{false, true} {
					emit(name, tag, e, m)
				}
			}
		}
	}
	for _, length := range []int{129, 16383, 16384, 16385} {
		emit(strings.Repeat("n", length), "", true, false)
		emit("a", strings.Repeat("t", length), false, true)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		draw := func(size int) string {
			raw := make([]byte, size)
			for i := range raw {
				raw[i] = byte(rng.Uint32())
			}
			return string(raw)
		}
		for range 20000 {
			emit(draw(rng.IntN(9)), draw(rng.IntN(9)), rng.Uint64()&1 == 0, rng.Uint64()&1 == 0)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_NEW_NAME"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
