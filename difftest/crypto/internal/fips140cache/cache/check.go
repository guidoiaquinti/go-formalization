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

type command struct {
	Op, Key, Check, Create, Value int
}
type fixture struct {
	Commands []command
	Want     string
}

func expected(r fixture) string {
	cache := map[int]int{}
	var receipts []string
	snapshot := func() string {
		parts := make([]string, 4)
		for i := range parts {
			if value, found := cache[i]; found {
				parts[i] = strconv.Itoa(value)
			} else {
				parts[i] = "-"
			}
		}
		return strings.Join(parts, ",")
	}
	for _, cmd := range r.Commands {
		if cmd.Op == 0 {
			delete(cache, cmd.Key)
			receipts = append(receipts, "evict:"+snapshot())
			continue
		}
		status, returned, observed, called := "ok", 0, "-", false
		cached, hit := cache[cmd.Key]
		if hit {
			observed = strconv.Itoa(cached)
		}
		switch {
		case hit && cmd.Check == 1:
			returned = cached
		case hit && cmd.Check == 2:
			status = "panic:check"
		default:
			called = true
			switch cmd.Create {
			case 1:
				status = "error"
			case 2:
				status = "panic:new"
			default:
				cache[cmd.Key] = cmd.Value
				if !hit && cmd.Key == 0 {
					status = "panic:cleanup"
				} else {
					returned = cmd.Value
				}
			}
		}
		receipts = append(receipts, fmt.Sprintf("%s:%d:%s:%t:%s", status, returned, observed, called, snapshot()))
	}
	return strings.Join(receipts, "|")
}

func main() {
	var rows []fixture
	for key := range 4 {
		for value := range 4 {
			for verify := range 3 {
				for create := range 3 {
					for replacement := range 4 {
						rows = append(rows, fixture{Commands: []command{
							{1, key, verify, create, value}, {1, key, 1, 0, value}, {1, key, verify, create, replacement},
							{1, (key + 1) % 4, 0, 0, 3}, {1, key, 0, 1, 0}, {0, key, 0, 0, 0}, {0, key, 0, 0, 0}, {1, key, 1, 0, replacement},
						}})
					}
				}
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			var row fixture
			for range 3 + random.Intn(12) {
				op := 1
				if random.Intn(5) == 0 {
					op = 0
				}
				row.Commands = append(row.Commands, command{op, random.Intn(4), random.Intn(3), random.Intn(3), random.Intn(4)})
			}
			rows = append(rows, row)
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		for i, c := range r.Commands {
			if i > 0 {
				input.WriteByte(' ')
			}
			fmt.Fprintf(&input, "%d %d %d %d %d", c.Op, c.Key, c.Check, c.Create, c.Value)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-fips140cache")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-crypto-fips140cache", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CRYPTO_FIPS_CACHE", file.Name()))
	must(check.TestInPackage("crypto/internal/fips140cache", "TestGoLeanFipsCache",
		"difftest/crypto/internal/fips140cache/cache/testdata/cache_test.go"))
	fmt.Printf("%d FIPS cache sequences agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
