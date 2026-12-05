package decodemeta

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"internal/coverage"
	"internal/coverage/encodemeta"
	"internal/coverage/slicewriter"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanDecodeMetaBlob(t *testing.T) {
	var rows bytes.Buffer
	wire := func(bytes []byte) string {
		parts := make([]string, len(bytes))
		for i, value := range bytes {
			parts[i] = strconv.Itoa(int(value))
		}
		return ":" + strings.Join(parts, ",")
	}
	observe := func(path, name, module string, funcs []coverage.FuncDesc, readonly bool, plan int, index uint32) {
		t.Helper()
		builder, err := encodemeta.NewCoverageMetaDataBuilder(path, name, module)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range funcs {
			builder.AddFunc(f)
		}
		var sink slicewriter.WriteSeeker
		if _, err := builder.Emit(&sink); err != nil {
			t.Fatal(err)
		}
		data := sink.BytesWritten()
		switch plan {
		case 2:
			binary.LittleEndian.PutUint32(data[40:], 1000)
		case 3:
			if len(funcs) > int(index) {
				binary.LittleEndian.PutUint32(data[44+4*index:], 0)
			}
		case 4:
			if len(funcs) > int(index) {
				binary.LittleEndian.PutUint32(data[44+4*index:], uint32(len(data)+1))
			}
		}
		fmt.Fprint(&rows, index)
		for _, value := range data {
			fmt.Fprintf(&rows, " %d", value)
		}
		d, err := NewCoverageMetaDataDecoder(data, readonly)
		if err != nil {
			if d != nil {
				t.Fatal("constructor returned a decoder with an error")
			}
			switch plan {
			case 2:
				rows.WriteString("|table-seek\n")
			default:
				t.Fatal(err)
			}
			return
		}
		if plan == 2 || d.PackagePath() != path || d.PackageName() != name ||
			d.ModulePath() != module || d.NumFuncs() != uint32(len(funcs)) {
			t.Fatal("unexpected decoder state")
		}
		fmt.Fprintf(&rows, "|%d%s%s%s ", d.NumFuncs(), wire([]byte(d.PackagePath())), wire([]byte(d.PackageName())), wire([]byte(d.ModulePath())))
		f := coverage.FuncDesc{Funcname: "stale", Units: []coverage.CoverableUnit{{StLine: 1}}}
		if err := d.ReadFunc(index, &f); err != nil {
			switch {
			case err.Error() == "illegal function index":
				rows.WriteString("index\n")
			case strings.HasPrefix(err.Error(), "malformed func offset "):
				rows.WriteString("offset-invalid\n")
			default:
				t.Fatal(err)
			}
			return
		}
		want := funcs[index]
		if f.Funcname != want.Funcname || f.Srcfile != want.Srcfile || f.Lit != want.Lit ||
			len(f.Units) != len(want.Units) {
			t.Fatal("incorrect function metadata")
		}
		fmt.Fprintf(&rows, "%t%s%s:", f.Lit, wire([]byte(f.Funcname)), wire([]byte(f.Srcfile)))
		for i, u := range f.Units {
			expected := want.Units[i]
			expected.Parent = 0
			if u != expected {
				t.Fatalf("unit %d: %+v, want %+v", i, u, expected)
			}
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprintf(&rows, "%d,%d,%d,%d,%d", u.StLine, u.StCol, u.EnLine, u.EnCol, u.NxStmts)
		}
		rows.WriteByte('\n')
	}
	for i := range 12 {
		observe("p", "pkg", "m", []coverage.FuncDesc{{Funcname: "f", Srcfile: "example.go", Lit: true}},
			i%2 != 0, i%5, uint32(i%3))
	}
	names := []string{"", "p", "é", "a.go", "\x00\xff"}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			funcs := make([]coverage.FuncDesc, random.Intn(5))
			for j := range funcs {
				units := make([]coverage.CoverableUnit, random.Intn(5))
				for k := range units {
					units[k] = coverage.CoverableUnit{StLine: random.Uint32(),
						StCol: random.Uint32(), EnLine: random.Uint32(), EnCol: random.Uint32(),
						NxStmts: random.Uint32(), Parent: random.Uint32()}
				}
				funcs[j] = coverage.FuncDesc{Funcname: names[random.Intn(len(names))],
					Srcfile: names[random.Intn(len(names))], Lit: random.Intn(2) == 0, Units: units}
			}
			plan := 0
			if i%2 == 0 {
				plan = random.Intn(5)
			}
			observe(names[1+random.Intn(len(names)-1)], names[random.Intn(len(names))],
				names[random.Intn(len(names))], funcs, i%3 == 0, plan, uint32(random.Intn(len(funcs)+2)))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_DECODEMETA_BLOB_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
