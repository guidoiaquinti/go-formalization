package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-template-literal-node-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cases := filepath.Join(dir, "nodes")
	const firstInput = "1 6 -9 1 1 255 0"
	firstOutput := []string{"5", ".", "255,0,46", "1", "5,-9,1,true",
		"12", "nil", "255,0,110,105,108", "1", "12,-9,1,true"}
	rows := firstInput + ";" + strings.Join(firstOutput, "|") + "\n" +
		"0 0 0 -1 1 255;5|.|255,46|panic|panic|12|nil|255,110,105,108|panic|panic\n" +
		"1 5 0 -1 0;5|.|panic|-1|5,0,-1,true|12|nil|panic|-1|12,0,-1,true\n"
	if err := os.WriteFile(cases, []byte(rows), 0600); err != nil {
		return err
	}
	fixture, err := filepath.Abs("difftest/text/template/parse/literal-nodes/testdata/literal_nodes_test.go")
	if err != nil {
		return err
	}
	goroot := runtime.GOROOT()
	source := filepath.Join(goroot, "src", "text", "template", "parse", "node.go")
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	virtualFixture := filepath.Join(filepath.Dir(source), "golean_literal_nodes_control_test.go")
	if _, err := os.Lstat(virtualFixture); !os.IsNotExist(err) {
		return fmt.Errorf("overlay test path must be absent: %s (%v)", virtualFixture, err)
	}
	goTool := filepath.Join(goroot, "bin", "go")
	if runtime.GOOS == "windows" {
		goTool += ".exe"
	}
	replacements := map[string]string{virtualFixture: fixture}
	overlay := filepath.Join(dir, "overlay.json")
	check := func(witness string) error {
		data, err := json.Marshal(struct{ Replace map[string]string }{replacements})
		if err != nil {
			return err
		}
		if err := os.WriteFile(overlay, data, 0600); err != nil {
			return err
		}
		command := exec.Command(goTool, "test", "-count=1", "-overlay", overlay,
			"-run", "^TestGoLeanLiteralNodes$", "text/template/parse")
		command.Env = append(os.Environ(),
			"GOLEAN_TEMPLATE_PARSE_LITERAL_NODES="+cases, "GOTOOLCHAIN=local",
			"GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=",
			"CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witness == "" && err == nil {
			return nil
		}
		if witness != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanLiteralNodes") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected witness %q, got %v\n%s", witness, err, output)
	}
	if err := check(""); err != nil {
		return err
	}

	for _, methods := range []struct {
		node, receiver             string
		mutatedBytes, literalBytes string
		base                       int
	}{
		{"DotNode", "d", "255,0,120", "46", 0},
		{"NilNode", "n", "255,0,120", "110,105,108", 5},
	} {
		mutations := []struct {
			method, body string
			observations map[int]string
		}{
			{"Type()", "return " + methods.receiver + ".NodeType", map[int]string{0: "6"}},
			{"String()", "return \"x\"",
				map[int]string{1: "x", 2: methods.mutatedBytes}},
			{"writeTo(", "sb.Reset()\n\tsb.WriteString(" + methods.receiver + ".String())",
				map[int]string{2: methods.literalBytes}},
			{"tree()", "return nil", map[int]string{3: "-1"}},
			{"Copy()", "return " + methods.receiver, map[int]string{4: "6,-9,1,false"}},
		}
		for _, mutation := range mutations {
			signature := fmt.Sprintf("func (%s *%s) %s", methods.receiver, methods.node, mutation.method)
			data, err := replaceBody(string(original), signature, mutation.body)
			if err != nil {
				return err
			}
			mutant := filepath.Join(dir, "mutant.go")
			if err := os.WriteFile(mutant, []byte(data), 0600); err != nil {
				return err
			}
			replacements[source] = mutant
			output := append([]string(nil), firstOutput...)
			for index, value := range mutation.observations {
				output[methods.base+index] = value
			}
			witness := fmt.Sprintf("input %q: Go returned %q, want %q",
				firstInput, strings.Join(output, "|"), strings.Join(firstOutput, "|"))
			if err := check(witness); err != nil {
				return fmt.Errorf("%s.%s: %w", methods.node, mutation.method, err)
			}
			fmt.Printf("%s.%s mutant rejected\n", methods.node, strings.TrimRight(mutation.method, "()"))
		}
	}
	fmt.Println("Go passed all three literal-node control profiles and the fixture rejected all ten mutants")
	return nil
}

func replaceBody(source, signature, body string) (string, error) {
	if strings.Count(source, signature) != 1 {
		return "", fmt.Errorf("expected exactly one matching method signature: %q", signature)
	}
	start := strings.Index(source, signature)
	open := strings.IndexByte(source[start:], '{')
	if open < 0 {
		return "", fmt.Errorf("method has no opening brace: %q", signature)
	}
	open += start
	close := strings.Index(source[open:], "\n}")
	if close < 0 {
		return "", fmt.Errorf("method has no closing brace: %q", signature)
	}
	return source[:open+1] + "\n\t" + body + source[open+close:], nil
}
