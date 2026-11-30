package main

import (
	"bufio"
	"bytes"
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
	Tok, Op    int
	Mask       uint64
	Rune       int32
	Identifier string
	Want       string
}

var tokenLabels = strings.Fields("EOF name literal op op= opop = := <- * ( [ { ) ] } , ; : . ... break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var")
var operatorLabels = strings.Fields(": ! <- ~ || && == != < <= > >= + - | ^ * / % & &^ << >>")

func oracle(c fixture) string {
	token, fast := fmt.Sprintf("token(%d)", c.Tok), "-"
	if c.Tok > 0 && c.Tok <= len(tokenLabels) {
		token = tokenLabels[c.Tok-1]
		fast = token
	}
	if c.Tok == len(tokenLabels)+1 {
		token = ""
		fast = ""
	}
	operator := fmt.Sprintf("Operator(%d)", c.Op)
	if c.Op > 0 && c.Op <= len(operatorLabels) {
		operator = operatorLabels[c.Op-1]
	}
	inSet := c.Tok < 64 && (c.Mask>>c.Tok)%2 == 1
	r := c.Rune
	lowered := r
	if uint32(r)/32%2 == 0 {
		lowered += 32
	}
	letter := strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz_", r)
	decimal := strings.ContainsRune("0123456789", r)
	hex := strings.ContainsRune("0123456789abcdefABCDEF", r)
	s := c.Identifier
	h := ((int(s[0]) % 4 * 16) ^ (int(s[1]) % 64)) + len(s)
	h %= 64
	return strings.Join([]string{token, operator, fast, strconv.FormatBool(inSet), fmt.Sprint(lowered),
		strconv.FormatBool(letter), strconv.FormatBool(decimal), strconv.FormatBool(hex), strconv.Itoa(h)}, "|")
}

func main() {
	f, err := os.CreateTemp("", "compiler-syntax-token-helpers-*")
	must(err)
	defer os.Remove(f.Name())
	defer f.Close()
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			fmt.Fprintln(&input, c.Tok, c.Op, c.Mask, uint32(c.Rune), c.Identifier[0], c.Identifier[1], len(c.Identifier))
		}
		for i, got := range check.LeanRows("godiff-compiler-syntax-token-helpers", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean %q oracle %q", label, rows[i], got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows matched lexical oracle\n", label, len(rows))
	}
	var fixed []fixture
	for tok := range 66 {
		for i := range 129 {
			r := int32(i) - 1
			id := tokenLabels[21+(tok+i)%25]
			fixed = append(fixed, fixture{tok, (tok + i) % 25, 1 << uint(tok%64), r, id, ""})
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := rng.Intn(64) + 2
				id := make([]byte, n)
				for j := range id {
					id[j] = byte('a' + rng.Intn(26))
				}
				tok, op := rng.Intn(72), rng.Intn(28)
				if i%7 == 0 {
					tok, op = int(rng.Int31()), int(rng.Int31())
				}
				rows[i] = fixture{tok, op, rng.Uint64(), int32(rng.Uint32()), string(id), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_SYNTAX_TOKEN_HELPERS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanSyntaxTokenHelpers", "difftest/cmd/compile/internal/syntax/token-helpers/testdata/helpers_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
