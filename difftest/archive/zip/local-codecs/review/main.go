package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Receiver, Method, Peer, Local, Initial, Install, Global int
	Want                                                    string
}

func main() {
	cases := []fixture{
		{0, 65535, 0, 0, 0, 1, 3, "nil|nil|assert|nil:nil"},
		{1, 255, 8, 0, 0, 0, 0, "present:0:absent|present:0:absent|found:0|found:0:found:0"},
		{1, 8, 65535, 1, 0, 1, 2, "present:1:present:5|present:1:present:5|found:4|found:4:found:1"},
		{1, 8, 0, 2, 1, 0, 2, "present:0:present:5|present:0:present:5|found:4|found:1:found:4"},
		{1, 65535, 8, 2, 0, 2, 3, "present:2:present:5|present:2:present:5|assert|assert:found:2"},
		{1, 0, 65535, 2, 2, 1, 1, "present:1:present:5|present:1:present:5|found:0|found:2:found:1"},
		{1, 8, 0, 2, 1, 0, 3, "present:0:present:5|present:0:present:5|assert|found:1:assert"},
		{1, 65535, 255, 2, 0, 0, 1, "present:0:present:5|present:0:present:5|found:0|found:0:found:0"},
	}
	file, err := os.CreateTemp("", "golean-zip-local-codecs-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.Receiver, c.Method, c.Peer, c.Local, c.Initial, c.Install, c.Global)
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_LOCAL_CODECS", file.Name()))
	const driver = "difftest/archive/zip/local-codecs/"
	const native = driver + "testdata/codecs_test.go"
	must(check.TestInPackage("archive/zip", "TestGoLeanLocalCodecs", native))
	must(check.TestInPackage("archive/zip", "TestGoLeanLocalCodecIsolation", native, driver+"review/testdata/isolation_test.go"))
	rows := check.LeanRows("godiff-zip-local-codecs", len(cases), &input)
	for i, result := range rows {
		if want := cases[i].Want; result != want {
			log.Fatalf("fixture %d: Lean %q, want %q", i, result, want)
		}
	}

	var rejected [4]int
	for _, c := range cases {
		fields := strings.Split(c.Want, "|")
		if c.Receiver != 0 && c.Install == 0 {
			_, peer, _ := strings.Cut(fields[0], ":")
			_, peer, _ = strings.Cut(peer, ":")
			if fields[0] != "absent:"+peer {
				rejected[0]++
			}
		}
		if c.Receiver != 0 && c.Local > 0 {
			if fields[1] != fmt.Sprintf("present:%d:absent", c.Install) {
				rejected[1]++
			}
		}
		if c.Global == 3 && fields[2] != "found:0" {
			rejected[2]++
		}
		if c.Receiver != 0 {
			alwaysGlobal := fields[2] + ":" + fields[2]
			if fields[3] != alwaysGlobal {
				rejected[3]++
			}
		}
	}
	if want := [4]int{4, 6, 3, 5}; rejected != want {
		log.Fatalf("mutation disagreements %v, want %v", rejected, want)
	}
	fmt.Printf("%d independent ZIP codec fixtures agree with pinned Go and Lean; mutation disagreements %v.\n", len(cases), rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
