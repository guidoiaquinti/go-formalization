package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type field struct {
	name  string
	value string
}

type fixture struct {
	tag   reflect.StructTag
	key   string
	value string
	found bool
}

func makeFixture(fields []field, spaces int, key string) fixture {
	var tag strings.Builder
	var value string
	found := false
	for _, field := range fields {
		tag.WriteString(strings.Repeat(" ", spaces))
		tag.WriteString(field.name)
		tag.WriteByte(':')
		tag.WriteString(strconv.Quote(field.value))
		if !found && field.name == key {
			found, value = true, field.value
		}
	}
	tag.WriteString(strings.Repeat(" ", spaces))
	return fixture{reflect.StructTag(tag.String()), key, value, found}
}

func render(value string) string {
	parts := make([]string, len(value))
	for i, b := range []byte(value) {
		parts[i] = strconv.Itoa(int(b))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func run() error {
	names := []string{"json", "xml", "db", "yaml", "name", "é", "item-name"}
	keys := append(append([]string{}, names...), "missing", "", "JSON")
	values := []string{"", "-", "value,omitempty", "embedded space", "a\"b", `x\y`, "é🙂", "\n\r\t", "\x00\xff"}
	fixtures := make([]fixture, 0, 62000)
	for _, key := range keys {
		fixtures = append(fixtures, makeFixture(nil, 0, key), makeFixture(nil, 3, key))
		for _, value := range values {
			for spaces := 1; spaces <= 3; spaces++ {
				fixtures = append(fixtures, makeFixture([]field{{"xml", ""}, {"json", value}, {"é", value}, {"json", "later"}}, spaces, key))
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			fields := make([]field, random.IntN(7))
			for i := range fields {
				fields[i] = field{names[random.IntN(len(names))], values[random.IntN(len(values))]}
			}
			fixtures = append(fixtures, makeFixture(fields, 1+random.IntN(4), keys[random.IntN(len(keys))]))
		}
	}
	var input strings.Builder
	for _, f := range fixtures {
		fmt.Fprintf(&input, "%d", len(f.key))
		for _, text := range []string{f.key, string(f.tag)} {
			for _, b := range []byte(text) {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-reflect-struct-tag", len(fixtures), strings.NewReader(input.String())) {
		f := fixtures[i]
		value, found := f.tag.Lookup(f.key)
		get := f.tag.Get(f.key)
		if value != f.value || found != f.found || get != f.value {
			return fmt.Errorf("tag %q key %q: lookup (%q, %t), get %q, want (%q, %t)", f.tag, f.key, value, found, get, f.value, f.found)
		}
		lookup := "nil"
		if found {
			lookup = render(value)
		}
		if want := lookup + " " + render(get); got != want {
			return fmt.Errorf("tag %q key %q: Lean %s, Go %s", f.tag, f.key, got, want)
		}
	}
	fmt.Printf("%d deterministic struct tags matched for StructTag.Lookup and StructTag.Get\n", len(fixtures))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
