package encodemeta

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"hash"
	"hash/fnv"
	"internal/coverage"
	"internal/coverage/slicereader"
	"internal/coverage/stringtab"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

type recordingHash struct {
	hash.Hash
	data bytes.Buffer
}

func (h *recordingHash) Write(b []byte) (int, error) {
	h.data.Write(b)
	return h.Hash.Write(b)
}

func TestGoLeanEncodeMetaBuilder(t *testing.T) {
	var rows bytes.Buffer
	wire := func(data []byte) string {
		parts := make([]string, len(data))
		for i, b := range data {
			parts[i] = strconv.Itoa(int(b))
		}
		return ":" + strings.Join(parts, ",")
	}
	symbol := func(code int) string {
		if code == 0 {
			return ""
		}
		return string(rune(65 + code))
	}
	observe := func(pkg, name, module, fn, file int, lit bool, units []coverage.CoverableUnit, testWord uint32) {
		t.Helper()
		f := coverage.FuncDesc{Funcname: symbol(fn), Srcfile: symbol(file), Units: units, Lit: lit}
		literal := 0
		if lit {
			literal = 1
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d %d %d", pkg, name, module, fn, file, literal, len(units), testWord)
		for _, u := range units {
			fmt.Fprintf(&rows, " %d %d %d %d %d %d", u.StLine, u.StCol, u.EnLine, u.EnCol, u.NxStmts, u.Parent)
		}
		wordHash := &recordingHash{Hash: fnv.New128a()}
		h32(testWord, wordHash, nil)
		direct := &recordingHash{Hash: fnv.New128a()}
		hashFuncDesc(direct, &f, nil)
		summary := HashFuncDesc(&f)
		if !bytes.Equal(summary[:], direct.Sum(nil)) {
			t.Fatal("descriptor digest differs from FNV-1a")
		}
		fmt.Fprintf(&rows, "|%s %s %s ", wire(wordHash.data.Bytes()), wire(direct.data.Bytes()), wire(summary[:]))
		b, err := NewCoverageMetaDataBuilder(symbol(pkg), symbol(name), symbol(module))
		if pkg == 0 {
			if b != nil || err == nil || err.Error() != "invalid empty package path" {
				t.Fatalf("empty package: %v, %v", b, err)
			}
			rows.WriteString("invalid\n")
			return
		}
		if err != nil || len(b.funcs) != 0 || len(b.tmp) != 0 || b.werr != nil || b.debug {
			t.Fatalf("constructor: %v", err)
		}
		initialReference := fnv.New128a()
		fmt.Fprint(initialReference, symbol(pkg), symbol(name), symbol(module))
		if !bytes.Equal(initialReference.Sum(nil), b.h.Sum(nil)) {
			t.Fatal("incorrect initial hash")
		}
		i := b.AddFunc(f)
		f.Lit = !f.Lit
		j := b.AddFunc(f)
		if i != 0 || j != 1 || len(b.funcs) != 2 {
			t.Fatal("unexpected function IDs")
		}
		var table bytes.Buffer
		if err := b.stab.Write(&table); err != nil {
			t.Fatal(err)
		}
		reader := stringtab.NewReader(slicereader.NewReader(table.Bytes(), false))
		reader.Read()
		var labels []string
		for i := range reader.Entries() {
			labels = append(labels, wire([]byte(reader.Get(uint32(i)))))
		}
		fmt.Fprintf(&rows, ":%d,%d,%d %d,%d %s %s/%s %s\n", b.pkgpath, b.pkgname, b.modpath, i, j, strings.Join(labels, "/"),
			wire(b.funcs[0].encoded), wire(b.funcs[1].encoded), wire(b.h.Sum(nil)))
	}
	for i := range 8 {
		observe(i%3, i%4, i%5, i%2, i%3, i%2 == 0, []coverage.CoverableUnit{{StLine: 127, EnLine: 128, Parent: 97}}, ^uint32(0))
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			units := make([]coverage.CoverableUnit, random.Intn(7))
			for i := range units {
				units[i] = coverage.CoverableUnit{StLine: random.Uint32(), StCol: random.Uint32(), EnLine: random.Uint32(),
					EnCol: random.Uint32(), NxStmts: random.Uint32(), Parent: random.Uint32()}
			}
			observe(random.Intn(5), random.Intn(5), random.Intn(5), random.Intn(5), random.Intn(5), random.Intn(2) == 0, units, random.Uint32())
		}
	}
	empty := HashFuncDesc(&coverage.FuncDesc{})
	t.Logf("HashFuncDesc(empty) = %s (FNV-1a)", hex.EncodeToString(empty[:]))
	if err := os.WriteFile(os.Getenv("GOLEAN_ENCODEMETA_BUILDER_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
