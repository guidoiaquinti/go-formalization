package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Op, Capacity, Size, Current, Count, Salt, S, T int
	Source                                         []byte
	Want                                           string
}

func main() {
	var cases []fixture
	for level := -10; level <= 20; level++ {
		cases = append(cases, fixture{Op: 0, Current: level}, fixture{Op: 3, Current: level})
	}
	for _, capacity := range []int{0, 208, 32768, 65535, 65536, 327675, 327676} {
		for _, size := range []int{0, min(32768, capacity), min(32769, capacity), capacity} {
			for _, current := range []int{-2147483648, -1, 0, 2147090436, 2147090437, 2147090438, 2147483647} {
				cases = append(cases, fixture{Op: 2, Capacity: capacity, Size: size, Current: current, Salt: 13})
				for _, count := range []int{0, 1, 208, 513} {
					cases = append(cases, fixture{Op: 1, Capacity: capacity, Size: size, Current: current, Count: count, Salt: 31})
				}
			}
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := 0; i < 20_000; i++ {
			c := fixture{Op: 1 + r.Intn(5), Current: int(int32(r.Uint32())), Salt: r.Intn(256)}
			if c.Op <= 2 {
				c.Capacity = r.Intn(88)
				c.Size = r.Intn(c.Capacity + 1)
				c.Count = r.Intn(48)
			}
			if c.Op >= 4 {
				n := 1 + r.Intn(401)
				c.Source = make([]byte, n)
				c.S = r.Intn(n + 1)
				c.T = r.Intn(c.S + 1)
				for j := range c.Source {
					c.Source[j] = byte(r.Intn(1 + i%11))
				}
				if i%3 == 0 && c.S > c.T {
					for j := c.S; j < n; j++ {
						c.Source[j] = c.Source[j-c.S+c.T]
					}
				}
			}
			cases = append(cases, c)
		}
	}
	var in bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&in, c.Op)
		switch c.Op {
		case 0, 3:
			fmt.Fprint(&in, " ", c.Current)
		case 1:
			fmt.Fprint(&in, " ", c.Capacity, " ", c.Size, " ", c.Current, " ", c.Count, " ", c.Salt)
		case 2:
			fmt.Fprint(&in, " ", c.Capacity, " ", c.Size, " ", c.Current, " ", c.Salt)
		default:
			fmt.Fprint(&in, " ", c.S, " ", c.T)
			for _, b := range c.Source {
				fmt.Fprint(&in, " ", b)
			}
		}
		fmt.Fprintln(&in)
	}
	for i, row := range check.LeanRows("godiff-flate-fast-history", len(cases), &in) {
		c := &cases[i]
		c.Want = row
		if c.Op >= 4 {
			end := len(c.Source)
			if c.Op == 4 {
				end = min(end, c.S+254)
			}
			count := 0
			for c.S+count < end && c.Source[c.S+count] == c.Source[c.T+count] {
				count++
			}
			if row != strconv.Itoa(count) {
				log.Fatalf("row %d: compiled Lean %q, independent prefix scan %d", i, row, count)
			}
		}
	}
	f, err := os.CreateTemp("", "flate-fast-history-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_FLATE_FAST_HISTORY", f.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanFastHistory", "difftest/compress/flate/fast-history/testdata/fast_history_test.go"))
	fmt.Printf("%d fast encoder history observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
