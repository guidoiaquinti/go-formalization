package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func queuePanic(run func()) (panicID int) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(runtime.Error); !ok {
				panic(p)
			}
			panicID = 1
		}
	}()
	run()
	return
}

func queueFlag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func queueWords(xs []uint32) string {
	digits := make([]string, len(xs))
	for i, x := range xs {
		digits[i] = strconv.FormatUint(uint64(x), 10)
	}
	return "[" + strings.Join(digits, ",") + "]"
}

func describeOnePassQueue(q *queueOnePass) string {
	return fmt.Sprintf("%d %d %s %s", q.size, q.nextIndex, queueWords(q.sparse), queueWords(q.dense))
}

func TestGoLeanRegexpOnePassQueue(t *testing.T) {
	sequence := newQueue(4)
	sequence.insert(3)
	sequence.insert(2)
	sequence.insert(3)
	if sequence.empty() || sequence.next() != 3 || sequence.next() != 2 || !sequence.empty() {
		t.Fatal("queue did not return distinct inserted keys in order")
	}
	sequence.clear()
	if sequence.contains(3) || !sequence.empty() {
		t.Fatal("cleared queue retained logical members")
	}
	dir := os.Getenv("GOLEAN_REGEXP_ONEPASS_QUEUE_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		fields := strings.Fields(row)
		number := func(n int) int {
			x, err := strconv.Atoi(fields[n])
			if err != nil {
				t.Fatalf("row %d: %v", i, err)
			}
			return x
		}
		requested, capacity, size, cursor, key := number(0), number(1), number(2), number(3), uint32(number(4))
		sparse, dense := make([]uint32, capacity), make([]uint32, capacity)
		for j := range sparse {
			sparse[j], dense[j] = uint32(number(j+5)), uint32(number(j+5+capacity))
		}
		restore := func() *queueOnePass {
			return &queueOnePass{sparse: slices.Clone(sparse), dense: slices.Clone(dense), size: uint32(size), nextIndex: uint32(cursor)}
		}
		constructed := "panic"
		if queuePanic(func() {
			q := newQueue(requested)
			if q.size != 0 || q.nextIndex != 0 || len(q.sparse) != requested || len(q.dense) != requested ||
				q.sparse == nil || q.dense == nil {
				t.Fatalf("row %d: invalid new queue shape", i)
			}
			if requested > 0 && &q.sparse[0] == &q.dense[0] {
				t.Fatalf("row %d: queue arrays share storage", i)
			}
			constructed = describeOnePassQueue(q)
		}) == 0 && requested < 0 {
			t.Fatalf("row %d: negative queue size accepted", i)
		}
		q := restore()
		first, second := q.sparse, q.dense
		q.clear()
		if !slices.Equal(q.sparse, sparse) || !slices.Equal(q.dense, dense) ||
			capacity > 0 && (&first[0] != &q.sparse[0] || &second[0] != &q.dense[0]) {
			t.Fatalf("row %d: clear modified backing arrays", i)
		}
		cleared := describeOnePassQueue(q)
		q = restore()
		contains, empty := q.contains(key), q.empty()
		if key >= uint32(capacity) && contains || cursor == size && !empty {
			t.Fatalf("row %d: queue bounds or cursor check disagrees", i)
		}
		inserted := queuePanic(func() { q.insert(key) })
		insertOut := fmt.Sprintf("%d %s", inserted, describeOnePassQueue(q))
		q = restore()
		inserted = queuePanic(func() { q.insertNew(key) })
		newOut := fmt.Sprintf("%d %s", inserted, describeOnePassQueue(q))
		q = restore()
		next := "panic"
		if queuePanic(func() { next = strconv.FormatUint(uint64(q.next()), 10) }) != 0 && q.nextIndex != uint32(cursor) {
			t.Fatalf("row %d: failed next advanced the cursor", i)
		}
		fmt.Fprintf(&output, "%s | %s | %d %d | %s | %s | %s %s\n", constructed, cleared,
			queueFlag(contains), queueFlag(empty), insertOut, newOut, next, describeOnePassQueue(q))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
