package gob

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type sequenceNested struct{ N int64 }
type sequenceWire struct{ Value sequenceNested }

func TestGoLeanGobDecoderState(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_DECODER_STATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	// Positive scripted values select a slot in the live-acquisition list.
	// The recorded operation uses the actual reusable logical identity.
	emitPool := func(script []int) {
		t.Helper()
		d := new(Decoder)
		var active []*decoderState
		ids := make(map[*decoderState]int)
		var free []int
		var out []string
		fmt.Fprint(rows, "0")
		verifyFree := func() string {
			var got []int
			p := d.freeList
			for range len(free) {
				if p == nil {
					t.Fatal("free list is too short")
				}
				id, ok := ids[p]
				if !ok {
					t.Fatal("unknown free-list state")
				}
				got = append(got, id)
				p = p.next
			}
			if p != nil || !slices.Equal(got, free) {
				t.Fatalf("free list got %v want %v", got, free)
			}
			parts := make([]string, len(got))
			for i, id := range got {
				parts[i] = strconv.Itoa(id)
			}
			return strings.Join(parts, ",")
		}
		for i, op := range script {
			if op == 0 {
				b := &decBuffer{data: []byte{byte(i)}}
				state := d.newDecoderState(b)
				if state == nil || state.b != b || state.dec != d || slices.Contains(active, state) {
					t.Fatal("wrong decoder state owner, buffer or identity")
				}
				id, seen := ids[state]
				if len(free) == 0 {
					if seen {
						t.Fatal("unexpected reuse when free list was empty")
					}
					id = len(ids)
					ids[state] = id
				} else {
					if !seen || id != free[0] {
						t.Fatalf("did not reuse head state: %d != %d", id, free[0])
					}
					free = free[1:]
				}
				active = append(active, state)
				fmt.Fprint(rows, " 0")
				out = append(out, fmt.Sprintf("%d:%s", id, verifyFree()))
			} else {
				at := op - 1
				state := active[at]
				active = slices.Delete(active, at, at+1)
				id := ids[state]
				free = append([]int{id}, free...)
				d.freeDecoderState(state)
				fmt.Fprintf(rows, " %d", id+1)
				out = append(out, "-:"+verifyFree())
			}
		}
		fmt.Fprintf(rows, "|%s\n", strings.Join(out, "|"))
	}
	// Parse the unsigned count and the signed identifier independently of Decoder.
	cutUint := func(data []byte) (uint64, int) {
		t.Helper()
		if len(data) == 0 {
			t.Fatal("empty integer in encoder output")
		}
		if data[0] < 128 {
			return uint64(data[0]), 1
		}
		n := 256 - int(data[0])
		if n > 8 || len(data) < n+1 {
			t.Fatal("invalid integer in encoder output")
		}
		var value uint64
		for _, b := range data[1 : n+1] {
			value = value*256 + uint64(b)
		}
		return value, n + 1
	}
	emitSequence := func(kind, boundary int, number int64) {
		t.Helper()
		var stream bytes.Buffer
		var source any = number
		if kind == 1 {
			source = sequenceWire{sequenceNested{number}}
		}
		if err := NewEncoder(&stream).Encode(source); err != nil {
			t.Fatal(err)
		}
		wire := stream.Bytes()
		var ids, lengths []int
		stop := len(wire)
		index := 0
		for index < len(wire) {
			size, prefix := cutUint(wire[index:])
			next := index + prefix + int(size)
			encoded, idWidth := cutUint(wire[index+prefix : next])
			id := int(encoded >> 1)
			if encoded%2 == 1 {
				id = ^id
			}
			if id >= 0 && boundary == 1 {
				stop = index
				break
			}
			ids = append(ids, id)
			lengths = append(lengths, int(size)-idWidth)
			index = next
		}
		if boundary == 2 {
			stop = 0
			ids = nil
			lengths = nil
		}
		d := NewDecoder(bytes.NewReader(wire[:stop]))
		id := d.decodeTypeSequence(false)
		wantID, wantLeft, wantDefs := -1, 0, 0
		wantStatus := "eof"
		for i, candidate := range ids {
			if candidate < 0 {
				wantDefs++
				if d.wireType[typeId(-candidate)] == nil {
					t.Fatalf("type %d not installed", candidate)
				}
			} else {
				wantID, wantLeft, wantStatus = candidate, lengths[i], "ok"
			}
		}
		if wantID < 0 && wantDefs > 0 {
			wantStatus = "unexpected-eof"
		}
		gotStatus := "ok"
		if errors.Is(d.err, io.EOF) {
			gotStatus = "eof"
		} else if errors.Is(d.err, io.ErrUnexpectedEOF) {
			gotStatus = "unexpected-eof"
		} else if d.err != nil {
			t.Fatal(d.err)
		}
		if int(id) != wantID || gotStatus != wantStatus || d.buf.Len() != wantLeft || len(d.wireType) != wantDefs {
			t.Fatalf("type sequence %d/%d: got id=%d status=%s bytes=%d types=%d", kind, boundary, id, gotStatus, d.buf.Len(), len(d.wireType))
		}
		fmt.Fprint(rows, "1")
		for i, id := range ids {
			fmt.Fprintf(rows, " %d %d", id, lengths[i])
		}
		fmt.Fprintf(rows, "|%d:%s:%d:%d\n", wantID, wantStatus, wantLeft, wantDefs)
		if wantID >= 0 {
			dest := reflect.New(reflect.TypeOf(source)).Elem()
			d.decodeValue(id, dest)
			if d.err != nil || dest.Interface() != source {
				t.Fatalf("type sequence value %v, %v", dest.Interface(), d.err)
			}
		}
	}
	for _, ops := range [][]int{{0}, {0, 1}, {0, 1, 0}, {0, 0, 2, 1, 0, 0}, {0, 0, 0, 2, 1, 0, 0, 2}} {
		emitPool(ops)
	}
	for kind := range 2 {
		for boundary := range 3 {
			for _, n := range []int64{0, -1, math.MinInt64, math.MaxInt64} {
				emitSequence(kind, boundary, n)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			ops := make([]int, 2+rng.IntN(10))
			active := 0
			for j := range ops {
				if active > 0 && rng.IntN(2) == 0 {
					ops[j] = 1 + rng.IntN(active)
					active--
				} else {
					active++
				}
			}
			emitPool(ops)
			emitSequence(i%2, rng.IntN(3), int64(rng.Uint64()))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
