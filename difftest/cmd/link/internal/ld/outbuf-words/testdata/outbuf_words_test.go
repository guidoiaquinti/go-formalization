package ld

import (
	"bufio"
	"cmd/internal/sys"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

type outWordOp struct {
	seek int64
	op   int
	word uint64
}

func outWordList[T ~uint8 | ~int64](values []T) string {
	items := make([]string, len(values))
	for i, value := range values {
		items[i] = strconv.FormatInt(int64(value), 10)
	}
	return "[" + strings.Join(items, ",") + "]"
}

func TestGoLeanLinkerOutBufWords(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_OUTBUF_WORDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(little int, ops []outWordOp) {
		t.Helper()
		arch := sys.ArchPPC64
		if little == 1 {
			arch = sys.ArchAMD64
		}
		buf := NewOutBuf(arch)
		if buf == nil || buf.arch != arch || buf.buf != nil || buf.heap != nil ||
			buf.f != nil || buf.name != "" || buf.isView || buf.encbuf != [8]byte{} {
			t.Fatal("NewOutBuf did not preserve the architecture or initialize empty state")
		}
		initial := buf.Offset()
		var offsets []int64
		fmt.Fprintf(out, "%d", little)
		for _, step := range ops {
			fmt.Fprintf(out, " %d %d %d", step.seek, step.op, step.word)
			buf.SeekSet(step.seek)
			if buf.Offset() != step.seek {
				t.Fatal("SeekSet did not move to the requested offset")
			}
			switch step.op {
			case 0:
				buf.Write8(uint8(step.word))
			case 1:
				if err := buf.WriteByte(byte(step.word)); err != nil {
					t.Fatal(err)
				}
			case 2:
				buf.Write16(uint16(step.word))
			case 3:
				buf.Write32(uint32(step.word))
			case 4:
				buf.Write32b(uint32(step.word))
			case 5:
				buf.Write64(step.word)
			case 6:
				buf.Write64b(step.word)
			}
			offsets = append(offsets, buf.Offset())
		}
		fmt.Fprintf(out, "\t%d|%s|%s\n", initial, outWordList(offsets), outWordList(buf.heap))
	}
	for little := range 2 {
		add(little, nil)
		add(little, []outWordOp{{math.MinInt64, 7, 0}, {-1, 7, 0}, {math.MaxInt64, 7, 0}})
		for _, shift := range []int64{0, 1, 3, 8, 15, 23} {
			for _, value := range []uint64{0, 1, 255, 0x0102030405060708, math.MaxUint64} {
				ops := make([]outWordOp, 7)
				for m := range ops {
					ops[m] = outWordOp{(shift + int64(m)*3) % 24, m, value}
				}
				add(little, ops)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			ops := make([]outWordOp, 7)
			for i, method := range random.Perm(len(ops)) {
				ops[i] = outWordOp{int64(random.IntN(24)), method, random.Uint64()}
			}
			add(random.IntN(2), ops)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
