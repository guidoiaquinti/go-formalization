package mvs

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/mod/module"
)

var resolverPaths = []string{"main.example/root", "x.example/a", "x.example/b", "x.example/c"}
var resolverVersions = []string{"none", "v1.0.0", "v1.1.0", "v1.2.0", ""}
var resolverErrors = []error{nil, errors.New("required failure"), errors.New("upgrade failure"), errors.New("previous failure")}

func resolverModule(id int) module.Version {
	return module.Version{Path: resolverPaths[id/5], Version: resolverVersions[id%5]}
}

func resolverID(m module.Version) int {
	return slices.Index(resolverPaths, m.Path)*5 + slices.Index(resolverVersions, m.Version)
}

func resolverModules(ids []int) []module.Version {
	out := make([]module.Version, len(ids))
	for i, id := range ids {
		out[i] = resolverModule(id)
	}
	return out
}

type resolverEntry struct {
	deps                    []int
	requiredError           int
	upgrade, upgradeError   int
	previous, previousError int
}

type resolverFixture struct{ entries [20]resolverEntry }

func (f *resolverFixture) Required(m module.Version) ([]module.Version, error) {
	entry := f.entries[resolverID(m)]
	return resolverModules(entry.deps), resolverErrors[entry.requiredError]
}
func (*resolverFixture) Max(_, a, b string) string {
	return resolverVersions[max(slices.Index(resolverVersions, a), slices.Index(resolverVersions, b))]
}
func (f *resolverFixture) Upgrade(m module.Version) (module.Version, error) {
	id := resolverID(m)
	entry := f.entries[id]
	if entry.upgrade == 0 {
		return m, resolverErrors[entry.upgradeError]
	}
	return resolverModule(entry.upgrade), resolverErrors[entry.upgradeError]
}
func (f *resolverFixture) Previous(m module.Version) (module.Version, error) {
	id := resolverID(m)
	entry := f.entries[id]
	if entry.previous == 0 {
		return resolverModule(id / 5 * 5), resolverErrors[entry.previousError]
	}
	return resolverModule(entry.previous), resolverErrors[entry.previousError]
}

func newResolver() resolverFixture {
	var f resolverFixture
	for i := range f.entries {
		path, version := i/5, i%5
		if path > 0 {
			f.entries[i].upgrade = path*5 + 2
		}
		if version > 0 {
			f.entries[i].previous = path*5 + version - 1
		}
	}
	return f
}

func resultIDs(list []module.Version) []int {
	var out []int
	for _, m := range list {
		out = append(out, resolverID(m))
	}
	return out
}

func showResultIDs(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.Itoa(id)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func verifyResolution(t *testing.T, rows *strings.Builder, op int, f *resolverFixture, targets, choices []int, want *string) {
	t.Helper()
	root := resolverModules(targets)
	var list []module.Version
	var err error
	switch op {
	case 0:
		list, err = BuildList(root, f)
	case 1:
		list, err = buildList(root, f, f.Upgrade)
	case 2:
		list, err = UpgradeAll(root[0], f)
	case 3:
		list, err = Upgrade(root[0], f, resolverModules(choices)...)
	case 4:
		base := make([]string, len(choices))
		for i, path := range choices {
			base[i] = resolverPaths[path]
		}
		list, err = Req(root[0], base, f)
	case 5:
		list, err = Downgrade(root[0], f, resolverModules(choices)...)
	}
	outcome := showResultIDs(resultIDs(list))
	if err != nil {
		var path []string
		if wrapped, ok := err.(*BuildListError); ok {
			for _, step := range wrapped.stack {
				mark := 0
				if step.nextReason == "updating to" {
					mark = 1
				}
				path = append(path, fmt.Sprintf("%d:%d", resolverID(step.m), mark))
			}
			err = wrapped.Err
		}
		cause := slices.Index(resolverErrors, err)
		if cause < 1 || list != nil {
			t.Fatalf("unexpected result %v, %v", list, err)
		}
		outcome = fmt.Sprintf("error %d [%s]", cause, strings.Join(path, ","))
	}
	if want != nil && outcome != *want {
		t.Fatalf("operation %d: got %s want %s", op, outcome, *want)
	}
	fmt.Fprintf(rows, "%d %d %d", op, len(targets), len(choices))
	for _, i := range targets {
		fmt.Fprintf(rows, " %d", i)
	}
	for _, i := range choices {
		fmt.Fprintf(rows, " %d", i)
	}
	for id, entry := range f.entries {
		if len(entry.deps) == 0 && entry.requiredError == 0 && entry.upgrade == 0 && entry.upgradeError == 0 &&
			entry.previous == 0 && entry.previousError == 0 {
			continue
		}
		up, previous := entry.upgrade, entry.previous
		if up == 0 {
			up = id
		}
		if previous == 0 {
			previous = id / 5 * 5
		}
		fmt.Fprintf(rows, " %d %d %d %d %d %d %d", id, len(entry.deps), entry.requiredError, up, entry.upgradeError,
			previous, entry.previousError)
		for _, dep := range entry.deps {
			fmt.Fprintf(rows, " %d", dep)
		}
	}
	fmt.Fprintf(rows, "|%s\n", outcome)
}

func closureMaximum(f *resolverFixture, roots []int, upgrade, additions []int) string {
	var reached [20]bool
	var selected [4]int
	changed := true
	for _, id := range roots {
		reached[id] = true
	}
	for _, id := range additions {
		reached[id] = true
	}
	for changed {
		changed = false
		for id, yes := range reached {
			if !yes {
				continue
			}
			var deps []int
			if id%5 != 0 {
				deps = append(deps, f.entries[id].deps...)
			}
			if upgrade != nil && upgrade[id/5] > 0 {
				deps = append(deps, upgrade[id/5])
			}
			for _, next := range deps {
				if !reached[next] {
					reached[next] = true
					changed = true
				}
			}
		}
	}
	for id, yes := range reached {
		if yes {
			selected[id/5] = max(selected[id/5], id%5)
		}
	}
	list := append([]int(nil), roots...)
	for path, v := range selected {
		if v > 0 && !slices.ContainsFunc(roots, func(id int) bool { return id/5 == path }) {
			list = append(list, path*5+v)
		}
	}
	return showResultIDs(list)
}

func TestGoLeanMVSResolution(t *testing.T) {
	var rows strings.Builder
	var counts [6]int
	emit := func(op int, f *resolverFixture, roots, choices []int, want *string) {
		verifyResolution(t, &rows, op, f, roots, choices, want)
		counts[op]++
	}
	expected := func(s string) *string { return &s }
	root := []int{3}
	f := newResolver()
	emit(0, &f, nil, nil, expected("[]"))
	emit(1, &f, nil, nil, expected("[]"))
	f.entries[3].deps = []int{6, 11}
	f.entries[6].deps = []int{12}
	f.entries[6].requiredError = 1
	f.entries[6].upgradeError = 2
	emit(0, &f, root, nil, expected("error 1 [3:0,6:0]"))
	emit(1, &f, root, nil, expected("error 1 [3:0,6:0]"))
	emit(4, &f, root, nil, expected("error 1 [3:0,6:0]"))
	emit(5, &f, root, nil, expected("error 1 [3:0,6:0]"))
	f.entries[6].requiredError = 0
	emit(2, &f, root, nil, expected("error 2 [3:0,6:0]"))
	f.entries[6].upgradeError = 0
	f.entries[7].requiredError = 1
	emit(1, &f, root, nil, expected("error 1 [3:0,6:1,7:0]"))
	emit(3, &f, root, []int{7}, expected("error 1 [3:0,6:1,7:0]"))
	f.entries[3].requiredError = 1
	emit(3, &f, root, nil, expected("error 1 []"))
	f = newResolver()
	f.entries[3].deps = []int{7}
	f.entries[7].deps = []int{12}
	emit(4, &f, root, nil, expected("[7]"))
	emit(4, &f, root, []int{2, 2}, expected("[7,12]"))
	emit(4, &f, root, []int{3}, expected("[7,19]"))
	emit(5, &f, root, []int{11}, expected("[3,6,11]"))
	f.entries[7].previousError = 3
	emit(5, &f, root, []int{11}, expected("error 3 []"))
	f = newResolver()
	f.entries[3].deps = []int{8}
	f.entries[8].previous = 6
	emit(5, &f, root, []int{7}, expected("[3,7]"))
	f = newResolver()
	f.entries[3].deps = []int{7, 12}
	emit(0, &f, []int{3, 12}, nil, expected("[3,12,7]"))
	emit(1, &f, []int{3, 12}, nil, expected("[3,12,7]"))
	nodes := []int{6, 7, 11, 12}
	options := []int{-1, 6, 7, 11, 12}
	for _, a := range options {
		for _, b := range options {
			for _, c := range options {
				for _, d := range options {
					f := newResolver()
					for index, id := range []int{a, b, c, d} {
						if id >= 0 {
							f.entries[nodes[index]].deps = []int{id}
						}
					}
					for mask := range 4 {
						f.entries[3].deps = nil
						if mask&1 != 0 {
							f.entries[3].deps = append(f.entries[3].deps, 7)
						}
						if mask&2 != 0 {
							f.entries[3].deps = append(f.entries[3].deps, 12)
						}
						emit(0, &f, root, nil, expected(closureMaximum(&f, root, nil, nil)))
						upgrade := []int{0, 7, 12, 0}
						emit(1, &f, root, nil, expected(closureMaximum(&f, root, upgrade, nil)))
						emit(2, &f, root, nil, expected(closureMaximum(&f, root, upgrade, nil)))
						choices := [][]int{nil, {6, 7}, {11, 12}, {7, 12}}[mask]
						var extra []int
						explicit := make([]int, 4)
						for _, id := range choices {
							explicit[id/5] = max(explicit[id/5], id)

						}
						for _, id := range explicit {
							if id != 0 {
								extra = append(extra, id)
							}
						}
						emit(3, &f, root, choices, expected(closureMaximum(&f, root, explicit, extra)))
						emit(4, &f, root, nil, nil)
						emit(5, &f, root, [][]int{nil, {6}, {11}, {5, 10}}[mask], nil)
					}
				}
			}
		}
	}
	t.Logf("resolution profile counts by operation: %v", counts)
	if err := os.WriteFile(os.Getenv("GOLEAN_MVS_RESOLUTION"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
