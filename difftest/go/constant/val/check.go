package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N            int64
	Split, Flags int
	Raw          []byte
	Want         string
}

func expected(c fixture) string {
	wire := make([]string, len(c.Raw))
	for i, b := range c.Raw {
		wire[i] = strconv.Itoa(int(b))
	}
	str := "string:" + strings.Join(wire, ",")
	if c.Flags&1 != 0 {
		str = "panic"
	}
	fields := []string{fmt.Sprintf("bool:%t", c.Flags&16 != 0), str, fmt.Sprintf("int64:%d", c.N)}
	for j, tag := range []string{"int", "rat", "float"} {
		i := j + 1
		value := strconv.Itoa(i)
		if c.Flags&(1<<i) != 0 {
			value = "nil"
		}
		fields = append(fields, tag+":"+value)
	}
	return strings.Join(append(fields, "nil", "nil", "nil"), "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-constant-val-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = expected(*c)
			fmt.Fprint(&input, c.N, " ", c.Split, " ", c.Flags)
			for _, b := range c.Raw {
				fmt.Fprint(&input, " ", b)
			}
			input.WriteByte('\n')
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-go-constant-val", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d gave %q expected %q", label, i, got, rows[i].Want)
			}
		}
		fmt.Printf("%s: %d Val dispatch rows\n", label, len(rows))
	}
	var fixed []fixture
	for flags := range 32 {
		for _, raw := range [][]byte{nil, {0}, {255, 0, 31}, []byte("éx")} {
			for i := 0; i <= len(raw); i++ {
				fixed = append(fixed, fixture{-1 << 63, i, flags, raw, ""})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				b := make([]byte, r.Intn(30))
				r.Read(b)
				rows[i] = fixture{int64(r.Uint64()), r.Intn(len(b) + 1), r.Intn(32), b, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_VAL", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantVal", "difftest/go/constant/val/testdata/val_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
