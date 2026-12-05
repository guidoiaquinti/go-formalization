package pods

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
)

func TestGoLeanPodsDirectories(t *testing.T) {
	t.Chdir(t.TempDir())
	type entry struct {
		name      string
		directory bool
	}
	catalog := map[string][]entry{
		"a": {{"covmeta.x", false}, {"covcounters.x.3.8", false}, {"covmeta.skipped", true},
			{"covcounters.x.2.1", true}, {"covcounters.y.4.0", false}},
		"b":     {{"covmeta.y", false}, {"covmeta.x", false}, {"covcounters.x.1.0", false}},
		"資料":    {{"covcounters.orphan.9.0", false}, {"covmeta.資料", false}, {"covcounters.資料.8.0", false}},
		"empty": nil,
	}
	for name, entries := range catalog {
		if err := os.Mkdir(name, 0700); err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			path := filepath.Join(name, e.name)
			var err error
			if e.directory {
				err = os.Mkdir(path, 0700)
			} else {
				err = os.WriteFile(path, nil, 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.WriteFile("regular", nil, 0600); err != nil {
		t.Fatal(err)
	}
	gold := []Pod{
		{MetaFile: "a/covmeta.x", CounterDataFiles: []string{"a/covcounters.x.3.8", "b/covcounters.x.1.0"}, Origins: []int{0, 1}, ProcessIDs: []int{3, 1}},
		{MetaFile: "b/covmeta.y", CounterDataFiles: []string{"a/covcounters.y.4.0"}, Origins: []int{0}, ProcessIDs: []int{4}},
	}
	if actual, err := CollectPods([]string{"a", "b"}, false); err != nil || !reflect.DeepEqual(actual, gold) {
		t.Fatalf("fixed directory fixture: got %+v, %v; want %+v", actual, err, gold)
	}
	wire := func(path string) string {
		fields := make([]string, len(path))
		for i := range len(path) {
			fields[i] = fmt.Sprint(path[i])
		}
		return strings.Join(fields, ",")
	}
	var rows bytes.Buffer
	encode := func(value string) {
		fmt.Fprintf(&rows, " %d", len(value))
		for i := range len(value) {
			fmt.Fprintf(&rows, " %d", value[i])
		}
	}
	observe := func(dirs []string) {
		t.Helper()
		fmt.Fprint(&rows, len(dirs))
		var failedAt *string
		for _, name := range dirs {
			encode(name)
			entries, ok := catalog[filepath.Clean(name)]
			if !ok {
				if failedAt == nil {
					failedAt = &name
				}
				rows.WriteString(" -1")
				continue
			}
			fmt.Fprintf(&rows, " %d", len(entries))
			for _, e := range entries {
				if e.directory {
					rows.WriteString(" 1")
				} else {
					rows.WriteString(" 0")
				}
				encode(e.name)
			}
		}
		actual, err := CollectPods(dirs, false)
		if failedAt != nil {
			var pathErr *os.PathError
			wantErr := syscall.ENOENT
			if *failedAt == "regular" {
				wantErr = syscall.ENOTDIR
			}
			if actual != nil || !errors.As(err, &pathErr) || pathErr.Path != *failedAt || !errors.Is(err, wantErr) {
				t.Fatalf("reading %v: got (%+v, %v), expected first failure at %q", dirs, actual, err, *failedAt)
			}
			fmt.Fprintf(&rows, "|error:%s\n", wire(pathErr.Path))
			return
		}
		if err != nil {
			t.Fatalf("reading %v: %v", dirs, err)
		}
		pods := make([]string, 0, len(actual))
		for _, pod := range actual {
			fields := []string{wire(pod.MetaFile)}
			for i, path := range pod.CounterDataFiles {
				fields = append(fields, fmt.Sprintf("%s:%d:%d", wire(path), pod.Origins[i], pod.ProcessIDs[i]))
			}
			pods = append(pods, strings.Join(fields, "/"))
		}
		fmt.Fprintf(&rows, "|[%s]\n", strings.Join(pods, ";"))
	}
	for _, dirs := range [][]string{
		nil, {"a"}, {"b"}, {"a", "b"}, {"b", "a"}, {"empty"}, {"資料"}, {"a", "a"},
		{"a/../b", "./a"}, {"missing", "a"}, {"a", "missing", "regular"}, {"b", "regular", "missing"},
	} {
		observe(dirs)
	}
	choices := []string{"a", "b", "資料", "empty", "./a", "a/../b", "b/", "missing", "regular", "不存在"}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			dirs := make([]string, random.Intn(7))
			for i := range dirs {
				dirs[i] = choices[random.Intn(len(choices))]
			}
			observe(dirs)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_PODS_DIRECTORIES_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
