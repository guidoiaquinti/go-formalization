package gob

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanGobDecodeCollections(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_DECODE_COLLECTIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	stateFor := func(source any) (*Decoder, *decoderState, []byte) {
		t.Helper()
		var wire bytes.Buffer
		if err := NewEncoder(&wire).Encode(source); err != nil {
			t.Fatal(err)
		}
		dec := NewDecoder(&wire)
		if dec.decodeTypeSequence(false); dec.err != nil {
			t.Fatal(dec.err)
		}
		state := dec.newDecoderState(&dec.buf)
		if d := state.decodeUint(); d != 0 {
			t.Fatalf("encoder singleton delta %d", d)
		}
		return dec, state, bytes.Clone(dec.buf.Bytes())
	}
	write := func(prefix string, payload []byte, want string) {
		fmt.Fprint(rows, prefix)
		for _, b := range payload {
			fmt.Fprintf(rows, " %d", b)
		}
		fmt.Fprintf(rows, "|%s\n", want)
	}
	overflow := errors.New("int64 collection overflow")
	emitSlice := func(values []int64, mode int) {
		t.Helper()
		dec, state, payload := stateFor(values)
		defer dec.freeDecoderState(state)
		var dest []int64
		switch mode {
		case 1:
			dest = make([]int64, 0, len(values)+2)
		case 2:
			dest = make([]int64, len(values)+2)
		case 3:
			dest = make([]int64, 0, len(values)/2)
		}
		for i := range dest {
			dest[i] = 777
		}
		wasNil := 0
		if dest == nil {
			wasNil = 1
		}
		priorCap := cap(dest)
		initial := dest[:priorCap]
		var helper decHelper
		if mode%2 == 1 {
			helper = decSliceHelper[reflect.Int64]
			if helper == nil {
				t.Fatal("missing int64 slice helper")
			}
		}
		dec.decodeSlice(state, reflect.ValueOf(&dest).Elem(), decInt64, overflow, helper)
		wantCap := max(priorCap, len(values))
		wantNil := wasNil == 1 && len(values) == 0
		if !slices.Equal(dest, values) || cap(dest) != wantCap || (dest == nil) != wantNil || dec.buf.Len() != 0 {
			t.Fatalf("slice mode %d: unexpected result %v cap %d nil %t left %d", mode, dest, cap(dest), dest == nil, dec.buf.Len())
		}
		if priorCap > 0 && len(values) > 0 {
			aliases := &initial[0] == &dest[0]
			if aliases != (priorCap >= len(values)) {
				t.Fatal("slice backing storage differed")
			}
		}
		if mode == 2 && (initial[len(values)] != 777 || initial[len(values)+1] != 777) {
			t.Fatal("decode overwrite past slice length")
		}
		parts := make([]string, len(dest))
		for i, v := range dest {
			parts[i] = strconv.FormatInt(v, 10)
		}
		write(fmt.Sprintf("0 %d %d", priorCap, wasNil), payload, fmt.Sprintf("%d:%t:0:%s", cap(dest), dest == nil, strings.Join(parts, ",")))
	}
	emitMap := func(values map[int64]int64, mode int) {
		t.Helper()
		dec, state, payload := stateFor(values)
		defer dec.freeDecoderState(state)
		var prior map[int64]int64
		if mode != 0 {
			prior = map[int64]int64{-1: 34, 0: 56}
		}
		want := make(map[int64]int64)
		maps.Copy(want, prior)
		maps.Copy(want, values)
		got := make(map[int64]int64)
		if mode == 2 {
			dest := map[int64]*int64{}
			for k, v := range prior {
				dest[k] = new(v)
			}
			old := maps.Clone(dest)
			target := reflect.ValueOf(&dest).Elem()
			dec.decodeMap(target.Type(), state, target, decInt64, decInt64, overflow)
			for k, p := range dest {
				if p == nil {
					t.Fatalf("nil allocated map element for %d", k)
				}
				_, updated := values[k]
				if updated && p == old[k] || !updated && p != old[k] {
					t.Fatalf("unexpected pointer identity for key %d", k)
				}
				got[k] = *p
			}
		} else {
			dest := prior
			target := reflect.ValueOf(&dest).Elem()
			dec.decodeMap(target.Type(), state, target, decInt64, decInt64, overflow)
			if dest == nil {
				t.Fatal("map remains nil")
			}
			if mode == 1 && !maps.Equal(prior, want) {
				t.Fatal("existing map wasn't updated in place")
			}
			got = dest
		}
		if !maps.Equal(got, want) || dec.buf.Len() != 0 {
			t.Fatalf("map mode %d: got %v, want %v", mode, got, want)
		}
		keys := slices.Sorted(maps.Keys(got))
		pairs := make([]string, len(keys))
		for i, k := range keys {
			pairs[i] = fmt.Sprintf("%d=%d", k, got[k])
		}
		write(fmt.Sprintf("1 %d", mode), payload, "false:0:"+strings.Join(pairs, ","))
	}
	for mode := range 4 {
		for _, values := range [][]int64{nil, {0}, {-1, 127, 128}, {math.MinInt64, math.MaxInt64}} {
			emitSlice(values, mode)
		}
	}
	for mode := range 3 {
		for _, values := range []map[int64]int64{{}, {0: 0}, {-1: 0, 3: 1}, {math.MinInt64: math.MaxInt64, 0: -1}} {
			emitMap(values, mode)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			values := make([]int64, rng.IntN(13))
			m := make(map[int64]int64)
			for j := range values {
				values[j] = int64(rng.Uint64())
				key := int64(rng.IntN(19) - 9)
				m[key] = values[j]
			}
			emitSlice(values, i%4)
			emitMap(m, i%3)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
