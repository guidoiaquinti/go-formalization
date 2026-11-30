package big

import (
	"bufio"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestGoLeanNatStack(t *testing.T) {
	oldProcs := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldProcs)
	oldGC := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(oldGC)
	defer func() { stackPool = sync.Pool{} }()

	file, err := os.Open(os.Getenv("GOLEAN_NAT_STACK"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))

	words := func(xs []Word) string {
		cells := make([]string, len(xs))
		for i, x := range xs {
			cells[i] = strconv.FormatUint(uint64(x), 10)
		}
		return strings.Join(cells, ",")
	}
	state := func(inner *stackInner) string {
		if inner == nil {
			return "-"
		}
		return fmt.Sprintf("%d:%s", len(inner.w), words(inner.w))
	}
	for row := 0; ; row++ {
		var c struct {
			Top, Count, Installed, PoolHit int
			Backing                        []uint64
			Want                           string
		}
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) && row > 0 {
			t.Logf("%d pinned scratch-stack rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		makeInner := func(top int) *stackInner {
			backing := make([]Word, len(c.Backing))
			for i, value := range c.Backing {
				backing[i] = Word(value)
			}
			return &stackInner{w: backing[:top]}
		}
		setupPool := func() *stackInner {
			stackPool = sync.Pool{}
			if c.PoolHit == 0 {
				return nil
			}
			hit := makeInner(0)
			stackPool.Put(hit)
			return hit
		}

		cold := getStack()
		hit := setupPool()
		picked := getStackInner()
		if picked == nil || hit != nil && picked != hit {
			t.Fatalf("row %d: pool selected wrong inner identity", row)
		}
		receipt := []string{state(cold.si), state(picked)}

		inner := makeInner(c.Top)
		mark := inner.save()
		res := inner.nat(c.Count)
		if len(res) != c.Count || cap(res) != c.Count ||
			len(res) > 0 && &res[0] != &inner.w[mark] {
			t.Fatalf("row %d: unexpected stack allocation view", row)
		}
		receipt = append(receipt, strconv.Itoa(mark), state(inner), words(res))
		inner.restore(mark)
		receipt = append(receipt, state(inner))
		stackPool = sync.Pool{}
		inner.free()
		receipt = append(receipt, state(inner))
		if getStackInner() != inner {
			t.Fatalf("row %d: released inner not returned to pool", row)
		}

		s := getStack()
		if c.Installed != 0 {
			s.si = makeInner(c.Top)
		}
		hit = setupPool()
		before := s.si
		mark = s.save()
		res = s.nat(c.Count)
		if before != nil && s.si != before ||
			before == nil && c.Count > 4 && (s.si == nil || hit != nil && s.si != hit) ||
			before == nil && c.Count <= 4 && s.si != nil {
			t.Fatalf("row %d: incorrect wrapper storage identity", row)
		}
		receipt = append(receipt, strconv.Itoa(mark), state(s.si), words(res))
		s.restore(mark)
		receipt = append(receipt, state(s.si))
		released := s.si
		stackPool = sync.Pool{}
		s.free()
		receipt = append(receipt, state(s.si))
		if s.si != released || released != nil && getStackInner() != released {
			t.Fatalf("row %d: incorrect wrapper release", row)
		}
		if got := strings.Join(receipt, "|"); got != c.Want {
			t.Fatalf("row %d %+v: got %q", row, c, got)
		}
	}
}
