package ld

import (
	"bufio"
	"bytes"
	"cmd/internal/sys"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func outStorageBytes(data []byte) string {
	strs := make([]string, len(data))
	for i, value := range data {
		strs[i] = strconv.Itoa(int(value))
	}
	return "[" + strings.Join(strs, ",") + "]"
}

func outStoragePanic(expected string, call func()) (code int) {
	defer func() {
		if failure := recover(); failure != nil {
			if failure != expected {
				panic(failure)
			}
			code = 2
		}
	}()
	call()
	return 0
}

func TestGoLeanLinkerOutBufStorage(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_OUTBUF_STORAGE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(mapLen, heapLen int, offset, start int64, useView bool, count int64, realMap bool) {
		t.Helper()
		mapped, heap := make([]byte, mapLen), make([]byte, heapLen)
		for i := range mapped {
			mapped[i] = byte(i + 10)
		}
		for i := range heap {
			heap[i] = byte(i + 100)
		}
		owner := OutBuf{arch: sys.ArchAMD64, name: "fixture", off: offset, buf: mapped, heap: heap, f: file}
		view := owner.View(uint64(start))
		if !view.isView || view.arch != owner.arch || view.name != owner.name || view.f != nil || owner.off != offset ||
			!bytes.Equal(view.buf, owner.buf) || !bytes.Equal(view.heap, owner.heap) {
			t.Fatal("View did not preserve the view and owner state")
		}
		if len(mapped) > 0 && &view.buf[0] != &owner.buf[0] ||
			len(heap) > 0 && &view.heap[0] != &owner.heap[0] {
			t.Fatal("View did not share the owner's backing slices")
		}
		if owner.isMmapped() != (mapLen != 0) || view.isMmapped() != owner.isMmapped() {
			t.Fatal("mapping status disagrees with mapped length")
		}
		mappedBit, viewBit, realBit := 0, 0, 0
		if view.isMmapped() {
			mappedBit = 1
		}
		if useView {
			viewBit = 1
		}
		if realMap {
			realBit = 1
		}
		loc := owner
		if useView {
			loc = *view
		}
		copyState := loc
		var location int64
		selectedHeap := loc.off+count > int64(mapLen)
		locStatus := outStoragePanic("cannot write to heap in parallel", func() {
			var selected []byte
			location, selected = loc.writeLoc(count)
			if selectedHeap {
				if len(selected) != len(loc.heap) || len(selected) > 0 && &selected[0] != &loc.heap[0] {
					t.Fatal("writeLoc did not return heap storage")
				}
			} else if len(selected) != len(loc.buf) || len(selected) > 0 && &selected[0] != &loc.buf[0] {
				t.Fatal("writeLoc did not return mapped storage")
			}
		})
		if locStatus == 0 && selectedHeap {
			locStatus = 1
		}
		if realMap {
			backing, err := os.CreateTemp(filepath.Dir(file.Name()), "mapping-")
			if err != nil {
				t.Fatal(err)
			}
			defer os.Remove(backing.Name())
			defer backing.Close()
			copyState.f = backing
			copyState.buf, copyState.heap = nil, nil
			if err := copyState.Mmap(uint64(mapLen)); err != nil {
				t.Fatal(err)
			}
			defer copyState.munmap()
			copy(copyState.buf, mapped)
			copyState.heap = bytes.Clone(heap)
		} else if !useView && mapLen > 0 {
			copyState.heap = nil
		}
		copied := false
		copyStatus := outStoragePanic("can't copyHeap a view", func() { copied = copyState.copyHeap() })
		if copied {
			copyStatus = 1
		}
		if realMap {
			want := append(bytes.Clone(mapped), heap...)
			disk := make([]byte, len(want))
			if _, err := copyState.f.ReadAt(disk, 0); err != nil || !bytes.Equal(disk, want) ||
				!bytes.Equal(copyState.buf, want) || len(copyState.heap) != 0 {
				t.Fatalf("mapped file did not retain the prefix and flush the heap: %x, %v", disk, err)
			}
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d\t", mapLen, heapLen, offset, start, viewBit, count, realBit)
		fmt.Fprintf(out, "%d:%d|%d:%d:%d:%s|%d:%d:%s:%s\n", view.off, mappedBit,
			locStatus, location, loc.off, outStorageBytes(loc.heap), copyStatus, copyState.off,
			outStorageBytes(copyState.buf), outStorageBytes(copyState.heap))
	}
	for mapLen := range 4 {
		for heapLen := range 4 {
			for _, offset := range []int64{0, 1, 3, 5} {
				for _, count := range []int64{0, 1, 2, 5} {
					for _, useView := range []bool{false, true} {
						add(mapLen, heapLen, offset, offset, useView, count, false)
					}
				}
			}
		}
	}
	add(4, 2, 1, math.MinInt64, true, 0, false)
	add(4, 2, 1, math.MaxInt64, false, 0, false)
	for _, mapLen := range []int{1, 8, 24} {
		for _, heapLen := range []int{0, 1, 7} {
			add(mapLen, heapLen, 1, 2, false, 3, true)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(random.IntN(21), random.IntN(21), int64(random.IntN(23)), int64(random.IntN(23)),
				random.IntN(2) == 1, int64(random.IntN(9)), false)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
