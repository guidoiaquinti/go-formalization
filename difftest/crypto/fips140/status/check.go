package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"runtime"
	"slices"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Digest, Reader, Verified int
	Want                     string
}

func main() {
	osID := slices.Index([]string{"darwin", "linux"}, runtime.GOOS)
	archID := slices.Index([]string{"arm64", "amd64"}, runtime.GOARCH)
	if osID < 0 || archID < 0 {
		log.Fatalf("FIPS status fixtures require darwin/linux on arm64/amd64, got %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	hashTypes := []int{0, 1, 2, 0, 1, 2, 3, 4, 5, 6, 7, 8}
	hasMarker := []int{1, 0, 0, 0, 0}
	var count int
	for index, setting := range []string{"", "off", "on", "only", "debug"} {
		var cases []fixture
		var input bytes.Buffer
		for digest, hashType := range hashTypes {
			for reader, marker := range hasMarker {
				for verified := range 2 {
					cases = append(cases, fixture{Digest: digest, Reader: reader, Verified: verified})
					fmt.Fprintf(&input, "%d %d %d %d %d %d\n", index, hashType, marker, verified, osID, archID)
				}
			}
		}
		compare(setting, cases, &input)
		count += len(cases)
	}
	fmt.Printf("%d FIPS status and type classification cases agree across five startup modes\n", count)
}

func compare(setting string, cases []fixture, input *bytes.Buffer) {
	file, err := os.CreateTemp("", "golean-fips-status")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-crypto-fips-status", len(cases), input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FIPS_STATUS", file.Name()))
	must(os.Setenv("GOLEAN_FIPS_MODE", setting))
	must(os.Setenv("GOFIPS140", "off"))
	must(check.TestInPackage("crypto/fips140", "TestGoLeanFIPSStatus",
		"difftest/crypto/fips140/status/testdata/status_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
