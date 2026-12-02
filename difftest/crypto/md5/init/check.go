package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const probePath = "difftest/crypto/md5/init/testdata/"

func probe(linkMD5 bool) []string {
	args := []string{"run", probePath + "probe.go"}
	if linkMD5 {
		args = append(args, probePath+"import_md5.go")
	}
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN="+runtime.Version(), "GOWORK=off",
		"GOENV=off", "GOFLAGS=", "GOEXPERIMENT=", "GOOS=", "GOARCH=", "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Fatalf("run registry probe: %v\n%s", err, out)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

func main() {
	before, after := probe(false), probe(true)
	if len(before) != 1 || len(after) != 3 {
		log.Fatalf("unexpected registry probes: before %q, after %q", before, after)
	}
	initial := strings.Fields(before[0])
	linked := strings.Fields(after[0])
	if len(initial) != 21 || len(linked) != 21 || initial[2] != "0" {
		log.Fatalf("unexpected registry slots: before %q, after %q", initial, linked)
	}
	wire := strings.Join(initial, " ") + "\n"
	initial[2] = "1"
	wantSlots := strings.Join(initial, " ")
	const wantState = "1732584193 4023233417 2562383102 271733878 0 0"
	if strings.Join(linked, " ") != wantSlots || after[1] != "*md5.digest 16 64 true" || after[2] != wantState {
		log.Fatalf("unexpected linked registry or constructor: %q", after)
	}
	got := check.LeanRows("godiff-md5-init", 1, strings.NewReader(wire))[0]
	if want := wantSlots + " " + wantState; got != want {
		log.Fatalf("Lean registry %q, want %q", got, want)
	}
	fmt.Println("MD5 initialization matched Lean across all 21 registry slots")
}
