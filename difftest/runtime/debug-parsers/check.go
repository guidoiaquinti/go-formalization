package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var byteGrammar = regexp.MustCompile(`^([+-]?[0-9]+)(B|KiB|MiB|GiB|TiB)?$`)

func bytesWant(s string) string {
	match := byteGrammar.FindStringSubmatch(s)
	if match == nil {
		return "0 false"
	}
	n, err := strconv.ParseInt(match[1], 10, 64)
	scale := map[string]int64{"": 1, "B": 1, "KiB": 1 << 10, "MiB": 1 << 20, "GiB": 1 << 30, "TiB": 1 << 40}[match[2]]
	if err != nil || n < 0 || n > math.MaxInt64/scale {
		return "0 false"
	}
	return fmt.Sprintf("%d true", n*scale)
}

func debugWant(text string, initial int64, incremental, preSeen bool) string {
	fields := strings.Split(text, ",")
	if incremental {
		for i, j := 0, len(fields)-1; i < j; i, j = i+1, j-1 {
			fields[i], fields[j] = fields[j], fields[i]
		}
	}
	value, seen, unknown := initial, preSeen, false
	for _, field := range fields {
		key, raw, hasEquals := strings.Cut(field, "=")
		if !hasEquals {
			continue
		}
		if key == "golean_telemetry" && incremental {
			unknown = true
		}
		if key != "tracebacklabels" || seen {
			continue
		}
		seen = incremental
		if parsed, err := strconv.ParseInt(raw, 10, 32); err == nil {
			value = parsed
		}
	}
	return fmt.Sprintf("%d %t %t", value, seen, unknown)
}

func run() error {
	vectors, err := os.CreateTemp("", "golean-runtime-debug-vectors-")
	if err != nil {
		return err
	}
	defer os.Remove(vectors.Name())
	defer vectors.Close()
	encoder := json.NewEncoder(vectors)
	var input strings.Builder
	var rows, wants []string
	add := func(row, want string) {
		fmt.Fprintln(&input, row)
		rows = append(rows, row)
		wants = append(wants, want)
	}
	amount := func(s string) { add("bytes|"+s, bytesWant(s)) }
	for _, s := range []string{"", "+", "-", "-1", " 1", "1 ", "０", "1KB", "0x10", "1_0", "KiB", "1kiB", "1PiB", "1.0MiB", "1iB", "1BB", "1-0", "1MIB"} {
		amount(s)
	}
	suffixes := []string{"", "B", "KiB", "MiB", "GiB", "TiB"}
	for i, suffix := range suffixes {
		shift := max(0, i-1) * 10
		edge := int64(math.MaxInt64 >> shift)
		for _, prefix := range []string{"0", "007", "+1", "+0", "-0", "-000", strconv.FormatInt(edge-1, 10), strconv.FormatInt(edge, 10), strconv.FormatUint(uint64(edge)+1, 10)} {
			amount(prefix + suffix)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			suffix := suffixes[rng.IntN(len(suffixes))]
			value := rng.Uint64()
			switch rng.IntN(5) {
			case 0:
				amount(strconv.FormatUint(value, 10) + suffix)
			case 1:
				amount(strconv.FormatUint(value>>16, 10) + suffix)
			case 2:
				amount("+" + strconv.FormatUint(value>>16, 10) + suffix)
			case 3:
				amount("-" + strconv.FormatUint(value>>16, 10) + suffix)
			case 4:
				amount(strconv.FormatUint(value>>16, 10) + "x" + suffix)
			}
		}
	}

	for _, text := range []string{"", "tracebacklabels=0", "tracebacklabels=1,tracebacklabels=0", ",tracebacklabels=1,,golean_telemetry=ok,", "tracebacklabels=0,tracebacklabels=bad", "tracebacklabels=bad,tracebacklabels=1", "tracebacklabels=2147483648", "tracebacklabels", "tracebacklabels=0=1,golean_telemetry=unknown", "tracebacklabels=+1"} {
		for _, mode := range []struct{ incremental, preSeen bool }{{}, {true, false}, {true, true}} {
			add(fmt.Sprintf("debug|%s|1|%t|%t", text, mode.incremental, mode.preSeen),
				debugWant(text, 1, mode.incremental, mode.preSeen))
		}
	}
	for _, fixture := range [][2]string{
		{"", "1 128"},
		{"tracebacklabels=0,profstackdepth=24", "0 24"},
		{"tracebacklabels=0,tracebacklabels=1,profstackdepth=2048", "1 1024"},
		{"golean_telemetry=ordinary,tracebacklabels=0,tracebacklabels=bad,profstackdepth=bad", "0 128"},
		{"profstackdepth=10,profstackdepth=48", "1 48"},
	} {
		add("boot|"+fixture[0], fixture[1])
	}

	for i, row := range rows {
		if err := encoder.Encode([2]string{row, wants[i]}); err != nil {
			return err
		}
	}
	if err := vectors.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DEBUG_FIXTURE_PATH", vectors.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DEBUG_FIXTURE_PATH")
	if err := overlay("TestGoLeanDebugParsers"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-debug-parsers", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("%s: Lean = %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic and seeded debug-parser rows.\n", len(wants))
	return nil
}

func overlay(test string) error {
	const dir = "difftest/runtime/debug-parsers/testdata/"
	return check.TestInPackage("runtime", test, dir+"export_test.go", dir+"debug_parsers_test.go")
}

func main() {
	var err error
	if len(os.Args) == 2 && os.Args[1] == "-contract-replay" {
		err = overlay("TestGoLeanByteGrammarReplay")
	} else {
		err = run()
	}
	if err != nil {
		log.Fatal(err)
	}
}
