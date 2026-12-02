package main

import (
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
	Input, Expected string
	Allow           bool
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(input, value string, size int, status string, allow bool) {
		var octets []string
		for _, b := range []byte(value) {
			octets = append(octets, strconv.Itoa(int(b)))
		}
		expect := fmt.Sprintf("%d|%s|%s", size, status, strings.Join(octets, ","))
		rows = append(rows, fixture{input, expect, allow})
		flag := 0
		if allow {
			flag = 1
		}
		fmt.Fprint(&wire, flag)
		for _, b := range []byte(input) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for _, allow := range []bool{false, true} {
		add("", "", 0, "eof", allow)
		add("²X,rest", "²X", len("²X"), "start", allow)
		add("界²_-rest", "界²_", len("界²_"), "ok", allow)
		add("\xff,rest", "\xff", 1, "start", allow)
	}
	add(`'a,b',rest`, "a,b", 5, "ok", true)
	add(`'a,b',rest`, "'a", 2, "start", false)
	add(`'a\'b',rest`, "a'b", 6, "ok", true)
	add(`'a"b',rest`, `a"b`, 5, "ok", true)
	add(`'\q',rest`, `'\q'`, 4, "badquote", true)
	add(`'a,b`, "'a", 2, "unterminated", true)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		alphabet := []rune("azAZ_09界²Ⅷ")
		for i := range 20000 {
			var body strings.Builder
			body.WriteByte('_')
			for range rng.Intn(20) {
				body.WriteRune(alphabet[rng.Intn(len(alphabet))])
			}
			value := body.String()
			allow := rng.Intn(2) == 1
			switch i % 4 {
			case 0:
				add(value+"-tail", value, len(value), "ok", allow)
			case 1:
				quoted := "'" + value + ",x'"
				if allow {
					add(quoted+",tail", value+",x", len(quoted), "ok", true)
				} else {
					add(quoted+",tail", "'"+value, 1+len(value), "start", false)
				}
			case 2:
				add("9"+value+",tail", "9"+value, 1+len(value), "start", allow)
			case 3:
				add("'"+value+`\n',tail`, value+"\n", len(value)+4, "ok", true)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-consume-tag-option", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-consume-tag-option-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_CONSUME_TAG_OPTION", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanConsumeTagOption", "difftest/encoding/json/v2/consume-tag-option/testdata/tag_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
