package path_test

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanLazybuf(t *testing.T) {
	var rows bytes.Buffer
	render := func(data []byte) string {
		fields := make([]string, len(data))
		for i, value := range data {
			fields[i] = strconv.Itoa(int(value))
		}
		return ":" + strings.Join(fields, ",")
	}
	catches := func(operation func()) (failed bool) {
		defer func() { failed = recover() != nil }()
		operation()
		return
	}
	observe := func(source, storage []byte, written, at int, value byte) {
		t.Helper()
		buffer := path.GoLeanNewLazybuf(string(source), bytes.Clone(storage), written)
		materialized := 0
		backing := source
		if storage != nil {
			materialized = 1
			backing = storage
		}
		var actual byte
		bounds := catches(func() { actual = buffer.Index(at) })
		wantBounds := at < 0 || at >= len(backing)
		if bounds != wantBounds || !bounds && actual != backing[at] {
			t.Fatalf("index %d with backing %v: got (%d, panic=%t)", at, backing, actual, bounds)
		}
		before := buffer.String()
		if before != string(backing[:written]) {
			t.Fatalf("string with backing %v and length %d = %q", backing, written, before)
		}
		failed := catches(func() { buffer.Append(value) })
		wantFailed := written == len(source)
		wantWritten := written
		wantStorage := bytes.Clone(storage)
		if wantStorage == nil && (wantFailed || source[written] != value) {
			wantStorage = make([]byte, len(source))
			copy(wantStorage, source[:written])
		}
		if !wantFailed {
			wantWritten++
			if wantStorage != nil {
				wantStorage[written] = value
			}
		}
		out := source
		if wantStorage != nil {
			out = wantStorage
		}
		afterSource, afterStorage, afterWritten := buffer.State()
		if failed != wantFailed || afterWritten != wantWritten || (afterStorage == nil) != (wantStorage == nil) ||
			!bytes.Equal(afterStorage, wantStorage) || afterSource != string(source) || buffer.String() != string(out[:wantWritten]) {
			t.Fatalf("append %d to source %v, storage %v, written %d: got (%q, %v, %d, panic=%t), want storage %v, written=%d, panic=%t",
				value, source, storage, written, afterSource, afterStorage, afterWritten, failed, wantStorage, wantWritten, wantFailed)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d", materialized, len(source), written, at, value)
		for _, data := range [][]byte{source, storage} {
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		if bounds {
			rows.WriteString("|panic")
		} else {
			fmt.Fprintf(&rows, "|%d", actual)
		}
		resultStorage := "-"
		if afterStorage != nil {
			resultStorage = render(afterStorage)
		}
		fmt.Fprintf(&rows, " %s %t %d %s %s\n", render([]byte(before)), failed, afterWritten, resultStorage, render([]byte(buffer.String())))
	}
	observe(nil, nil, 0, -1, 0)
	observe(nil, []byte{}, 0, 0, 255)
	for i := range 10 {
		observe([]byte{0, '/', 255, 7}, nil, i%5, i/2-1, []byte{0, 8, 255}[i%3])
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			source := make([]byte, random.Intn(33))
			random.Read(source)
			written := random.Intn(len(source) + 1)
			position := random.Intn(len(source)+2) - 1
			value := byte(random.Intn(256))
			var storage []byte
			if i%2 == 0 {
				storage = make([]byte, len(source))
				random.Read(storage)
			} else if i%4 == 1 && written < len(source) {
				value = source[written]
			}
			observe(source, storage, written, position, value)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_PATH_LAZYBUF_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
