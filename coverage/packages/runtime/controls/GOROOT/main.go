package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const lateRoot = "/review/later/environment"

const childSource = `package main
import ("encoding/json"; "os"; "runtime")
type phase struct { Root, Live string; Set bool }
func main() {
	var phases []phase
	for i:=0; i<4; i++ {
		switch i {
		case 1: if err := os.Setenv("GOROOT", "/review/later/environment"); err != nil { panic(err) }
		case 2: if err := os.Unsetenv("GOROOT"); err != nil { panic(err) }
		case 3: if err := os.Setenv("GOROOT", ""); err != nil { panic(err) }
		}
		live, set := os.LookupEnv("GOROOT")
		phases = append(phases, phase{runtime.GOROOT(), live, set})
	}
	if err := json.NewEncoder(os.Stdout).Encode(phases); err != nil { panic(err) }
}
`

type envValue struct {
	value string
	set   bool
}

type phase struct {
	Root string
	Live string
	Set  bool
}

type observation struct {
	want     string
	startup  envValue
	fallback string
	trimpath bool
	phase    phase
}

func withoutGOROOT(env []string) []string {
	var clean []string
	for _, entry := range env {
		if !strings.HasPrefix(entry, "GOROOT=") {
			clean = append(clean, entry)
		}
	}
	return clean
}

func fallback(value, defaultRoot string) string {
	if value != "" {
		return value
	}
	return defaultRoot
}

func run() error {
	pin, err := os.ReadFile(".go-version")
	if err != nil {
		return err
	}
	version := "go" + strings.TrimSpace(string(pin))
	if runtime.Version() != version {
		return fmt.Errorf("control uses %s, expected %s", runtime.Version(), version)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	env := withoutGOROOT(os.Environ())
	root := os.Getenv("GOLEAN_PINNED_GOROOT")
	if root == "" {
		query := exec.CommandContext(ctx, "go", "env", "GOROOT")
		query.Env = append(env, "GOTOOLCHAIN="+version, "GOENV=off", "GOFLAGS=", "GOWORK=off")
		raw, err := query.CombinedOutput()
		if err != nil {
			return fmt.Errorf("pinned go env GOROOT: %w\n%s", err, raw)
		}
		root = strings.TrimSpace(string(raw))
	}
	if root == "" {
		return fmt.Errorf("pinned toolchain root is empty")
	}
	work, err := os.MkdirTemp("", "golean-goroot-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	source := filepath.Join(work, "probe.go")
	if err := os.WriteFile(source, []byte(childSource), 0600); err != nil {
		return err
	}
	var observations []observation
	for _, trim := range []bool{false, true} {
		exe := filepath.Join(work, "probe")
		flags := []string{"build", "-o", exe}
		defaultRoot := root
		if trim {
			flags = append(flags, "-trimpath")
			defaultRoot = ""
		}
		build := exec.CommandContext(ctx, filepath.Join(root, "bin", "go"), append(flags, source)...)
		build.Env = append(env, "GOROOT="+root, "GOTOOLCHAIN=local", "GOENV=off", "GOFLAGS=", "GOWORK=off",
			"GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH, "CGO_ENABLED=0")
		if out, err := build.CombinedOutput(); err != nil {
			return fmt.Errorf("build trimpath=%t: %w\n%s", trim, err, out)
		}
		for _, startup := range []envValue{
			{}, {"", true}, {"/review/a/../override//", true}, {" relative root ", true}, {"  ", true},
		} {
			probe := exec.CommandContext(ctx, exe)
			probe.Env = append([]string(nil), env...)
			if startup.set {
				probe.Env = append(probe.Env, "GOROOT="+startup.value)
			}
			raw, err := probe.CombinedOutput()
			if err != nil {
				return fmt.Errorf("run trimpath=%t startup=%+v: %w\n%s", trim, startup, err, raw)
			}
			var phases []phase
			if err := json.Unmarshal(raw, &phases); err != nil || len(phases) != 4 {
				return fmt.Errorf("invalid child observations: %q, %v", raw, err)
			}
			want := fallback(startup.value, defaultRoot)
			for i, p := range phases {
				setup := []envValue{startup, {lateRoot, true}, {}, {"", true}}[i]
				if p.Set != setup.set || p.Live != setup.value {
					return fmt.Errorf("child environment phase %d: got %+v, want %+v", i, p, setup)
				}
				observations = append(observations, observation{want, startup, defaultRoot, trim, p})
			}
		}
	}
	for _, impl := range []struct {
		name    string
		want    int
		observe func(observation) string
	}{
		{"Go", 0, func(o observation) string { return o.phase.Root }},
		{"live env", 22, func(o observation) string { return fallback(o.phase.Live, o.fallback) }},
		{"always fallback", 24, func(o observation) string { return o.fallback }},
		{"empty override", 4, func(o observation) string {
			if o.startup.set {
				return o.startup.value
			}
			return o.fallback
		}},
		{"trimpath suppresses override", 12, func(o observation) string {
			if o.trimpath {
				return ""
			}
			return fallback(o.startup.value, o.fallback)
		}},
		{"trim spaces", 16, func(o observation) string {
			return fallback(strings.TrimSpace(o.startup.value), o.fallback)
		}},
		{"clean path", 8, func(o observation) string {
			if o.startup.value != "" {
				return filepath.Clean(o.startup.value)
			}
			return o.fallback
		}},
	} {
		failures := 0
		for _, o := range observations {
			if impl.observe(o) != o.want {
				failures++
			}
		}
		if failures != impl.want {
			return fmt.Errorf("%s: %d mismatches, want %d", impl.name, failures, impl.want)
		}
		fmt.Printf("%s: %d/%d mismatches\n", impl.name, failures, len(observations))
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
