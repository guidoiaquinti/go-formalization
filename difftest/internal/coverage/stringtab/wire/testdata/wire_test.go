package stringtab

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"internal/coverage/slicereader"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

var goLeanStringTabError = errors.New("scripted callback failure")

type goLeanStringTabSink struct {
	calls  [][]byte
	failAt int
	short  bool
}

func (s *goLeanStringTabSink) Write(data []byte) (int, error) {
	i := len(s.calls)
	s.calls = append(s.calls, bytes.Clone(data))
	if i == s.failAt {
		if s.short {
			if len(data) == 0 {
				return 1, nil
			}
			return len(data) - 1, nil
		}
		return 0, goLeanStringTabError
	}
	return len(data), nil
}

func TestGoLeanStringTableWire(t *testing.T) {
	var rows strings.Builder
	render := func(data []byte) {
		for i, b := range data {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, b)
		}
	}
	observe := func(failAt int, short bool, index, cut int, left, right []byte) {
		table := Writer{strs: []string{string(left), string(right)}}
		table.InitWriter()
		sink := &goLeanStringTabSink{failAt: failAt, short: short}
		err := table.Write(sink)
		code := 0
		if err != nil {
			switch err.Error() {
			case "writing string table: scripted callback failure":
				code = 1
			case "short write emitting stringtab uleb":
				code = 2
			case "short write emitting stringtab":
				code = 3
			default:
				t.Fatal(err)
			}
		}
		plan := [][]byte{{2}, binary.AppendUvarint(nil, uint64(len(left))), left,
			binary.AppendUvarint(nil, uint64(len(right))), right}
		wantCalls := len(plan)
		if failAt >= 0 && failAt < wantCalls {
			wantCalls = failAt + 1
		}
		if len(sink.calls) != wantCalls {
			t.Fatalf("expected %d callback calls, got %d", wantCalls, len(sink.calls))
		}
		for i, data := range sink.calls {
			if !bytes.Equal(data, plan[i]) {
				t.Fatalf("call %d: want %x got %x", i, plan[i], data)
			}
		}
		wire := bytes.Join(plan, nil)
		end := min(cut, len(wire))
		source := slicereader.NewReader(wire[:end:end], false)
		reader := NewReader(source)
		initialCount := reader.Entries()
		if reader.r != source || initialCount != 0 {
			t.Fatal("NewReader initialized the wrong fields")
		}
		failed := false
		func() {
			defer func() {
				if recover() != nil {
					failed = true
				}
			}()
			reader.Read()
		}()
		if !failed && (reader.Entries() != 2 || reader.Get(0) != string(left) || reader.Get(1) != string(right)) {
			t.Fatal("decoded contents differ")
		}
		flag := 0
		if short {
			flag = 1
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d", failAt, flag, index, len(left), len(right), cut)
		for _, data := range [][]byte{left, right} {
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		fmt.Fprintf(&rows, "|%d:", code)
		render(table.tmp)
		for _, call := range sink.calls {
			rows.WriteString(" b:")
			render(call)
		}
		fmt.Fprintf(&rows, " / %d %t %d %d ", initialCount, failed, source.Offset(), reader.Entries())
		func() {
			defer func() {
				if recover() != nil {
					rows.WriteString("panic")
				}
			}()
			got := reader.Get(uint32(index))
			rows.WriteString("ok:")
			render([]byte(got))
		}()
		rows.WriteString(" / ")
		for i, s := range reader.strs {
			if i != 0 {
				rows.WriteByte(' ')
			}
			rows.WriteString("s:")
			render([]byte(s))
		}
		rows.WriteString(" ;\n")
	}
	for i := range 80 {
		observe(i%7-1, i%2 == 0, i%3, []int{0, 1, 2, 3, 7, 130, 259, 260}[i%8],
			bytes.Repeat([]byte{0xff}, []int{0, 1, 127, 128}[i%4]), []byte{0, 255})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			a, b := make([]byte, j%9), make([]byte, j%11)
			for _, data := range [][]byte{a, b} {
				for i := range data {
					data[i] = byte(random.Uint32())
				}
			}
			observe(j%7-1, j%2 == 0, j%3, random.IntN(len(a)+len(b)+4), a, b)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_STRINGTAB_WIRE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
