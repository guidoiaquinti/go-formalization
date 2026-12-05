package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Name   []byte
	Fields []*[]*[]byte
	Want   int
}

func compare() error {
	var cases []fixture
	var input strings.Builder
	add := func(name []byte, fields []*[]*[]byte) {
		writeName := func(value []byte) {
			fmt.Fprint(&input, len(value))
			for _, b := range value {
				fmt.Fprint(&input, " ", b)
			}
		}
		writeName(name)
		decisive := []int{}
		identity := 0
		for _, field := range fields {
			if field == nil {
				fmt.Fprint(&input, " -1")
				decisive = append(decisive, -2)
				continue
			}
			for _, id := range *field {
				if id == nil {
					fmt.Fprint(&input, " -1")
					decisive = append(decisive, -2)
					continue
				}
				fmt.Fprint(&input, " ", identity, " ")
				writeName(*id)
				if string(*id) == string(name) {
					decisive = append(decisive, identity)
				}
				identity++
			}
		}
		want := -1
		if len(decisive) > 0 {
			want = decisive[0]
		}
		cases = append(cases, fixture{name, fields, want})
		input.WriteByte('\n')
	}
	field := func(ids ...*[]byte) *[]*[]byte {
		if ids == nil {
			ids = []*[]byte{}
		}
		return &ids
	}
	x, y, empty, raw := []byte("X"), []byte("Y"), []byte{}, []byte{0xff, 0}
	add(x, nil)
	add(x, []*[]*[]byte{})
	add(x, []*[]*[]byte{field(), field(&y)})
	add(x, []*[]*[]byte{field(&y, &x), field(&x), nil})
	add(x, []*[]*[]byte{field(&y), nil, field(&x)})
	add(x, []*[]*[]byte{field(nil, &x)})
	add(empty, []*[]*[]byte{field(&empty)})
	add(raw, []*[]*[]byte{field(&empty), field(&raw, nil)})

	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		rawName := func() []byte {
			name := make([]byte, random.IntN(10))
			for i := range name {
				name[i] = byte(random.Uint32())
			}
			return name
		}
		for range 17000 {
			name := rawName()
			fields := make([]*[]*[]byte, random.IntN(7))
			for i := range fields {
				if random.IntN(12) == 0 {
					continue
				}
				ids := make([]*[]byte, random.IntN(6))
				for j := range ids {
					switch random.IntN(8) {
					case 0:
					case 1, 2:
						ids[j] = &name
					default:
						value := rawName()
						ids[j] = &value
					}
				}
				fields[i] = &ids
			}
			add(name, fields)
		}
	}
	dir, err := os.MkdirTemp("", "golean-doc-type-param-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "cases.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DOC_TYPE_PARAM_CASES", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_TYPE_PARAM_CASES")
	const fixture = "difftest/go/doc/type-param/testdata/type_param_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanLookupTypeParam", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-type-param", len(cases), strings.NewReader(input.String())) {
		if got != strconv.Itoa(cases[i].Want) {
			return fmt.Errorf("case %d: Lean returned %q, want %d", i, got, cases[i].Want)
		}
	}
	fmt.Printf("Go and Lean agreed on %d lookupTypeParam cases\n", len(cases))
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
