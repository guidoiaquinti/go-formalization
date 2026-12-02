package cipher

import (
	"bytes"
	"runtime"
	"testing"
)

func invokeSliceForAppend(input []byte, extra int) (head, tail []byte, raised any) {
	defer func() { raised = recover() }()
	head, tail = sliceForAppend(input, extra)
	return
}

func TestGoLeanSliceForAppend(t *testing.T) {
	for capacity := range 9 {
		for length := 0; length <= capacity; length++ {
			for extra := -2; extra <= 8; extra++ {
				backing := make([]byte, capacity)
				for i := range backing {
					backing[i] = byte(i + 1)
				}
				input := backing[:length]
				head, tail, raised := invokeSliceForAppend(input, extra)
				if extra < 0 {
					if _, ok := raised.(runtime.Error); !ok {
						t.Fatalf("length %d, capacity %d, extra %d: expected bounds panic, got %v", length, capacity, extra, raised)
					}
					continue
				}
				total := length + extra
				reused := total <= capacity
				want := append(bytes.Clone(input), make([]byte, extra)...)
				if reused {
					want = backing[:total]
				}
				if raised != nil || len(head) != total || len(tail) != extra ||
					!bytes.Equal(head, want) || !bytes.Equal(tail, want[length:]) {
					t.Fatalf("length %d, capacity %d, extra %d: got %x %x %v, want %x", length, capacity, extra, head, tail, raised, want)
				}
				if total != 0 && capacity != 0 && (&head[0] == &backing[0]) != reused {
					t.Fatalf("length %d, capacity %d, extra %d: wrong backing array reuse", length, capacity, extra)
				}
				if extra != 0 {
					tail[0] ^= 0xff
					if head[length] != tail[0] {
						t.Fatal("tail does not alias head")
					}
				}
			}
		}
	}
	head, tail := sliceForAppend(nil, 0)
	if head != nil || tail != nil {
		t.Fatal("zero append to nil must preserve nil slices")
	}
}
