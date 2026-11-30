package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Text    []byte
	Failure int
	Want    string
}

// Stable byte suffix comparison provides input independent of Go's index builder.
func offsets(text []byte) []int {
	p := make([]int, len(text))
	for i := range p {
		p[i] = i
	}
	slices.SortFunc(p, func(a, b int) int { return bytes.Compare(text[a:], text[b:]) })
	return p
}

func oracle(text []byte, positions []int, failure int) string {
	var header [10]byte
	binary.PutVarint(header[:], int64(len(text)))
	offers := []string{hex.EncodeToString(header[:]), hex.EncodeToString(text)}
	var payload []byte
	emit := func() {
		binary.PutVarint(header[:], int64(len(payload)+10))
		offers = append(offers, hex.EncodeToString(header[:])+hex.EncodeToString(payload))
		payload = payload[:0]
	}
	for _, v := range positions {
		if len(payload)+20 > 16384 {
			emit()
		}
		payload = binary.AppendUvarint(payload, uint64(v))
	}
	if len(payload) > 0 {
		emit()
	}
	failed := failure > 0 && failure <= len(offers)
	if failed {
		offers = offers[:failure]
	}
	return fmt.Sprintf("%t/%s", failed, strings.Join(offers, "/"))
}

func main() {
	f, err := os.CreateTemp("", "golean-index-write-*.gob")
	must(err)
	defer os.Remove(f.Name())
	buf := bufio.NewWriter(f)
	enc := gob.NewEncoder(buf)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			order := offsets(c.Text)
			c.Want = oracle(c.Text, order, c.Failure)
			must(enc.Encode(*c))
			fmt.Fprint(&input, c.Failure, " ", len(c.Text))
			for _, b := range c.Text {
				fmt.Fprint(&input, " ", b)
			}
			for _, i := range order {
				fmt.Fprint(&input, " ", i)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-suffixarray-index-write", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d length %d failed exact write trace", label, i, len(rows[i].Text))
			}
		}
		fmt.Printf("%s: %d index write rows\n", label, len(rows))
	}
	var fixed []fixture
	for length := range 8 {
		for code := range 1 << length {
			text := make([]byte, length)
			for i := range text {
				text[i] = byte(255 * (code >> i & 1))
			}
			for fail := range 5 {
				fixed = append(fixed, fixture{text, fail, ""})
			}
		}
	}
	compare("fixed", fixed)
	for _, size := range []int{8186, 8251, 16450} {
		text := bytes.Repeat([]byte{0}, size)
		for _, failure := range []int{0, 3, 4} {
			compare("chunk boundary", []fixture{{text, failure, ""}})
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				data := make([]byte, r.Intn(45))
				_, err := r.Read(data)
				must(err)
				rows[i] = fixture{data, r.Intn(5), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_INDEX_WRITE", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanIndexWrite", "difftest/index/suffixarray/index-write/testdata/write_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
