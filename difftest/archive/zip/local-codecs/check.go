package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Receiver, Method, Peer, Local, Initial, Install, Global int
	Want                                                    string
}

func boundaries() []fixture {
	var rows []fixture
	for receiver := range 2 {
		for _, method := range []int{0, 8, 255, 65535} {
			for local := range 3 {
				for initial := range 3 {
					for install := range 3 {
						for global := range 4 {
							rows = append(rows, fixture{receiver, method, method ^ 65535,
								local, initial, install, global, ""})
						}
					}
				}
			}
		}
	}
	return rows
}

func main() {
	f, err := os.CreateTemp("", "golean-zip-local-codecs-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, c.Receiver, c.Method, c.Peer, c.Local, c.Initial, c.Install, c.Global)
		}
		for i, result := range check.LeanRows("godiff-zip-local-codecs", len(rows), &input) {
			rows[i].Want = result
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				method := rng.Intn(1 << 16)
				peer := rng.Intn(1<<16 - 1)
				if peer >= method {
					peer++
				}
				rows[i] = fixture{rng.Intn(2), method, peer, rng.Intn(3), rng.Intn(3),
					rng.Intn(3), rng.Intn(4), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_LOCAL_CODECS", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanLocalCodecs",
		"difftest/archive/zip/local-codecs/testdata/codecs_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
