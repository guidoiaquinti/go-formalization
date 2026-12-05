package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-template-control-node-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cases := filepath.Join(dir, "nodes")
	const firstInput = "1 6 -9 7 1 1 2 2 254 60 62 254 255 0"
	const left, right, prefix = "\xfe<", ">\xfe", "\xff\x00"
	firstOutput := []string{
		encode(left + "break" + right), encode(prefix + left + "break" + right), "1", "21,-9,7,1,true",
		encode(left + "continue" + right), encode(prefix + left + "continue" + right), "1", "22,-9,7,1,true",
	}
	rows := firstInput + ";" + strings.Join(firstOutput, "|") + "\n" +
		"0 0 0 0 1 1 0 0 255;panic|panic|panic|panic|panic|panic|panic|panic\n" +
		"1 0 1 -2 -1 1 0 0 255;panic|panic|-1|21,1,-2,-1,true|panic|panic|-1|22,1,-2,-1,true\n" +
		"1 0 1 -2 0 0 0 0;" + encode("break") + "|panic|0|21,1,-2,0,true|" +
		encode("continue") + "|panic|0|22,1,-2,0,true\n"
	if err := os.WriteFile(cases, []byte(rows), 0600); err != nil {
		return err
	}
	fixture, err := filepath.Abs("difftest/text/template/parse/control-nodes/testdata/control_nodes_test.go")
	if err != nil {
		return err
	}
	goroot := runtime.GOROOT()
	source := filepath.Join(goroot, "src", "text", "template", "parse", "node.go")
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	virtualFixture := filepath.Join(filepath.Dir(source), "golean_control_nodes_control_test.go")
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
			"-run", "^TestGoLeanControlNodes$", "text/template/parse")
		command.Env = append(os.Environ(),
			"GOLEAN_TEMPLATE_PARSE_CONTROL_NODES="+cases, "GOTOOLCHAIN=local",
			"GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=",
			"CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witness == "" && err == nil {
			return nil
		}
		if witness != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanControlNodes") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected witness %q, got %v\n%s", witness, err, output)
	}
	if err := check(""); err != nil {
		return err
	}

	for _, methods := range []struct {
		node, receiver, keyword string
		base                    int
	}{
		{"BreakNode", "b", "break", 0},
		{"ContinueNode", "c", "continue", 4},
	} {
		suffix := methods.keyword + right
		mutations := []struct {
			method, body string
			observations map[int]string
		}{
			{"String()", fmt.Sprintf("return %q + %s.tr.rightDelim", methods.keyword, methods.receiver),
				map[int]string{0: encode(suffix), 1: encode(prefix + suffix)}},
			{"writeTo(", "sb.Reset(); sb.WriteString(" + methods.receiver + ".String())",
				map[int]string{1: encode(left + suffix)}},
			{"tree()", "return nil", map[int]string{2: "-1"}},
			{"Copy()", "return " + methods.receiver, map[int]string{3: "6,-9,7,1,false"}},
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
				return fmt.Errorf("%s.%s: %w", methods.node, strings.TrimRight(mutation.method, "()"), err)
			}
			fmt.Printf("%s.%s mutant rejected\n", methods.node, strings.TrimRight(mutation.method, "()"))
		}
	}
	fmt.Println("Go passed all four control-node profiles; the fixture rejected all eight mutants")
	return nil
}

func encode(data string) string {
	fields := []string{"0"}
	for i := range len(data) {
		fields = append(fields, strconv.Itoa(int(data[i])))
	}
	return strings.Join(fields, ",")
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
	close := strings.IndexByte(source[open:], '}')
	if close < 0 {
		return "", fmt.Errorf("method has no closing brace: %q", signature)
	}
	return source[:open+1] + " " + body + " " + source[open+close:], nil
}
