package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func observeMethodSetAdd(methods methodSet, m *Func) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	methods.add(m)
	return false
}

func TestGoLeanMethodSetAdd(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_METHOD_ADD_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(name string, storage, entry, argument, level, oldLevel int) {
		t.Helper()
		var methods methodSet
		var m *Func
		if argument != 0 {
			m = &Func{Name: name, Level: level, Doc: "i", Recv: "r", Orig: "o",
				Decl: &ast.FuncDecl{}, Examples: []*Example{{Name: "incoming"}}}
		}
		otherKey := name + "\x00"
		guard := &Func{Name: "guard"}
		var old *Func
		if storage != 0 {
			methods = methodSet{otherKey: guard}
			switch entry {
			case 1:
				methods[name] = nil
			case 2, 3:
				old = &Func{Name: "x", Level: oldLevel, Doc: "old", Recv: "r", Orig: "o",
					Decl: &ast.FuncDecl{}, Examples: []*Example{{Name: "old"}}}
				if entry == 3 {
					old.Decl = nil
				}
				methods[name] = old
			case 4:
				old = m
				methods[name] = old
			}
		}
		checkInput := func() {
			if m != nil && (m.Name != name || m.Level != level || m.Doc != "i" || m.Recv != "r" ||
				m.Orig != "o" || m.Decl == nil || len(m.Examples) != 1 || m.Examples[0].Name != "incoming") {
				t.Fatal("methodSet.add mutated incoming Func")
			}
			if old != nil && old != m && (old.Name != "x" || old.Level != oldLevel || old.Doc != "old" ||
				old.Recv != "r" || old.Orig != "o" || (old.Decl == nil) != (entry == 3) ||
				len(old.Examples) != 1 || old.Examples[0].Name != "old") {
				t.Fatal("methodSet.add mutated existing Func")
			}
		}
		panicked := observeMethodSetAdd(methods, m)
		checkInput()
		got, present := methods[name]
		panicExpected := storage == 0 || argument == 0
		if panicked != panicExpected {
			t.Fatalf("profile %q %d/%d/%d %d/%d: got panic %t, want %t",
				name, storage, entry, argument, level, oldLevel, panicked, panicExpected)
		}
		observation := ""
		switch {
		case panicExpected:
			if got != old || present != (storage != 0 && entry != 0) {
				t.Fatal("methodSet.add wrote a key before panic")
			}
			observation = "panic"
		case old == nil || m.Level < old.Level:
			if !present || got != m {
				t.Fatal("methodSet.add did not install the exact incoming pointer")
			}
		case m.Level == old.Level:
			if !present || got == nil || got == old || got == m || got == guard || got.Name != name ||
				got.Level != m.Level || got.Decl != nil || got.Doc != "" || got.Recv != "" ||
				got.Orig != "" || got.Examples != nil {
				t.Fatalf("methodSet.add synthesized an incorrect conflict: %+v", got)
			}
		default:
			if !present || got != old {
				t.Fatal("methodSet.add changed an existing shallower method")
			}
			observation = "retained"
		}
		if storage != 0 {
			wantLen := 1
			if present {
				wantLen++
			}
			if methods[otherKey] != guard || len(methods) != wantLen {
				t.Fatal("methodSet.add changed an unrelated key")
			}
		}

		fmt.Fprintf(out, "%d %d %d %d %d", storage, entry, argument, level, oldLevel)
		nameParts := make([]string, len(name))
		for i := range len(name) {
			fmt.Fprintf(out, " %d", name[i])
			nameParts[i] = strconv.Itoa(int(name[i]))
		}
		if observation == "" {
			id, decl := 3, 0
			if got == m {
				id, decl = 1, 1
			}
			observation = fmt.Sprintf("%d:%s:%d:%d:%t:%t:%t:%t", id, strings.Join(nameParts, ","), got.Level,
				decl, got.Doc == "", got.Recv == "", got.Orig == "", got.Examples != nil)
		}
		fmt.Fprintf(out, "~%s\n", observation)
	}
	emit("", 1, 0, 1, 0, 0)
	emit("_", 1, 1, 1, 0, 0)
	emit("\xff\x00", 1, 3, 1, math.MinInt, math.MaxInt)
	emit("\xff\x00", 1, 3, 1, math.MaxInt, math.MinInt)
	emit("T", 1, 3, 1, 0, 0)
	emit("T", 1, 2, 1, math.MinInt, math.MinInt)
	emit("T", 1, 2, 1, math.MaxInt, math.MaxInt)
	emit("T", 1, 4, 1, -3, 99)
	emit("T", 1, 0, 0, 0, 0)
	emit("T", 1, 2, 0, 0, 0)
	emit("T", 0, 0, 1, 0, 0)
	emit("T", 0, 0, 0, 0, 0)
	for i := range 256 {
		emit(string([]byte{byte(i)}), 1, i%5, 1, i%5, i%7)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			name := make([]byte, rng.IntN(21))
			for i := range name {
				name[i] = byte(rng.Uint32())
			}
			level, oldLevel := int(rng.Uint64()), int(rng.Uint64())
			if rng.IntN(3) == 0 {
				oldLevel = level
			}
			emit(string(name), min(1, rng.IntN(8)), rng.IntN(5), min(1, rng.IntN(11)), level, oldLevel)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
