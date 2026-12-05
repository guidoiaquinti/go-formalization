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
	dir, err := os.MkdirTemp("", "golean-template-bool-node-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cases := filepath.Join(dir, "nodes")
	const rows = "1 0 6 -9 1 1 255 0;false|255,0,102,97,108,115,101|1|2,-9,1,false,true\n" +
		"1 1 2 0 -1 1;true|116,114,117,101|-1|2,0,-1,true,true\n" +
		"1 1 2 12 0 0;true|panic|0|2,12,0,true,true\n" +
		"0 0 0 0 -1 1 255;panic|panic|panic|panic\n"
	if err := os.WriteFile(cases, []byte(rows), 0600); err != nil {
		return err
	}
	fixture, err := filepath.Abs("difftest/text/template/parse/bool-node/testdata/bool_node_test.go")
	if err != nil {
		return err
	}
	goroot := runtime.GOROOT()
	source := filepath.Join(goroot, "src", "text", "template", "parse", "node.go")
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	virtualFixture := filepath.Join(filepath.Dir(source), "golean_bool_node_control_test.go")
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
			"-run", "^TestGoLeanBoolNode$", "text/template/parse")
		command.Env = append(os.Environ(),
			"GOLEAN_TEMPLATE_PARSE_BOOL_NODES="+cases, "GOTOOLCHAIN=local",
			"GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=",
			"CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witness == "" && err == nil {
			return nil
		}
		if witness != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanBoolNode") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected witness %q, got %v\n%s", witness, err, output)
	}
	if err := check(""); err != nil {
		return err
	}

	mutations := []struct {
		original, replacement, witness string
	}{
		{
			"return b.tr.newBool(b.Pos, b.True)",
			"return b",
			"false|255,0,102,97,108,115,101|1|6,-9,1,false,false",
		},
		{
			"func (b *BoolNode) String() string {\n\tif b.True {",
			"func (b *BoolNode) String() string {\n\tif !b.True {",
			"true|255,0,116,114,117,101|1|2,-9,1,false,true",
		},
		{
			"func (b *BoolNode) tree() *Tree {\n\treturn b.tr",
			"func (b *BoolNode) tree() *Tree {\n\treturn nil",
			"false|255,0,102,97,108,115,101|-1|2,-9,1,false,true",
		},
		{
			"func (b *BoolNode) writeTo(sb *strings.Builder) {\n\tsb.WriteString",
			"func (b *BoolNode) writeTo(sb *strings.Builder) {\n\tsb.Reset()\n\tsb.WriteString",
			"false|102,97,108,115,101|1|2,-9,1,false,true",
		},
	}
	mutant := filepath.Join(dir, "mutant.go")
	for _, mutation := range mutations {
		if strings.Count(string(original), mutation.original) != 1 {
			return fmt.Errorf("expected exactly one matching method body in %s: %q", source, mutation.original)
		}
		data := strings.Replace(string(original), mutation.original, mutation.replacement, 1)
		if err := os.WriteFile(mutant, []byte(data), 0600); err != nil {
			return err
		}
		replacements[source] = mutant
		if err := check(mutation.witness); err != nil {
			return err
		}
		fmt.Println(mutation.witness)
	}
	fmt.Println("Go passed all four BoolNode control profiles and the fixture rejected all four mutants")
	return nil
}
