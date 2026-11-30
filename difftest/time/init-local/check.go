package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Present bool
	TZ      string
	Prior   int
	Want    string
}

type environmentCase struct {
	Present bool
	TZ      string
	Found   bool
	Offset  int
}

func writeTZif(path string, offset int, abbreviation string) {
	data := make([]byte, 51+len(abbreviation))
	copy(data, "TZif")
	binary.BigEndian.PutUint32(data[36:], 1)
	binary.BigEndian.PutUint32(data[40:], uint32(len(abbreviation)+1))
	binary.BigEndian.PutUint32(data[44:], uint32(offset))
	copy(data[50:], abbreviation)
	must(os.MkdirAll(filepath.Dir(path), 0700))
	must(os.WriteFile(path, data, 0600))
}

func cases(root, sources string) []environmentCase {
	absolute := filepath.Join(root, "absolute-zone")
	badAbsolute := filepath.Join(root, "bad-absolute")
	valid := "GoLeanFixture/Named"
	bad := "GoLeanFixture/Malformed"
	writeTZif(absolute, -123, "ABS")
	writeTZif(filepath.Join(sources, valid), 451, "NAMED")
	must(os.WriteFile(badAbsolute, []byte("malformed"), 0600))
	must(os.WriteFile(filepath.Join(sources, bad), []byte("malformed"), 0600))
	var hostFound bool
	var hostOffset int
	if data, err := os.ReadFile("/etc/localtime"); err == nil {
		if zone, err := time.LoadLocationFromTZData("localtime", data); err == nil {
			hostFound = true
			_, hostOffset = time.Unix(0, 0).In(zone).Zone()
		}
	}
	result := []environmentCase{{false, "", hostFound, hostOffset}}
	for _, value := range []string{"", ":", "UTC", ":UTC", "::UTC", " UTC", "\xff",
		badAbsolute, filepath.Join(root, "missing"), bad, "GoLeanFixture/Missing"} {
		result = append(result, environmentCase{true, value, false, 0})
	}
	for _, value := range []string{absolute, ":" + absolute} {
		result = append(result, environmentCase{true, value, true, -123})
	}
	for _, value := range []string{valid, ":" + valid} {
		result = append(result, environmentCase{true, value, true, 451})
	}
	for _, value := range []string{"/etc/localtime", ":/etc/localtime"} {
		result = append(result, environmentCase{true, value, hostFound, hostOffset})
	}
	result = append(result, environmentCase{true, "Etc/UTC", true, 0})
	return result
}

func main() {
	root, err := os.MkdirTemp("", "golean-time-init-local-root-*")
	must(err)
	defer os.RemoveAll(root)
	sources := filepath.Join(root, "sources")
	profiles := cases(root, sources)
	f, err := os.CreateTemp("", "golean-time-init-local-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []environmentCase, priors []int) {
		var input bytes.Buffer
		for i, c := range rows {
			fmt.Fprint(&input, bit(c.Present), " ", bit(c.Found), " ", c.Offset, " ", priors[i])
			for _, b := range []byte(c.TZ) {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-init-local", len(rows), &input) {
			c := rows[i]
			must(enc.Encode(fixture{c.Present, c.TZ, priors[i], got}))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	var fixed []environmentCase
	var prior []int
	for _, c := range profiles {
		for _, offset := range []int{0, -777, 1234} {
			fixed = append(fixed, c)
			prior = append(prior, offset)
		}
	}
	compare("boundaries", fixed, prior)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]environmentCase, 5000)
			prior := make([]int, len(rows))
			for i := range rows {
				rows[i] = profiles[rng.Intn(len(profiles))]
				if i%7 == 0 {
					name := fmt.Sprintf("GoLeanMissing/%d", rng.Uint64())
					if rng.Intn(2) == 0 {
						name = ":" + name
					}
					rows[i] = environmentCase{Present: true, TZ: name}
				}
				prior[i] = rng.Intn(172801) - 86400
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows, prior)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_INIT_LOCAL", f.Name()))
	must(os.Setenv("GOLEAN_TIME_INIT_LOCAL_SOURCE", strings.TrimSuffix(sources, "/")))
	must(check.TestInPackage("time", "TestGoLeanInitLocal", "difftest/time/init-local/testdata/export_test.go",
		"difftest/time/init-local/testdata/local_test.go"))
}

func bit(flag bool) int {
	if flag {
		return 1
	}
	return 0
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
