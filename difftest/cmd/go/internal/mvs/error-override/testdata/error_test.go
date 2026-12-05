package mvs

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/mod/module"
)

var errorFixtureModules = [...]module.Version{
	{},
	{Path: "main.example/mod"},
	{Path: "a.example/mod", Version: "v1.0.0"},
	{Path: "b.example/mod", Version: "v2.0.0"},
	{Path: "a.example/mod", Version: "v2.0.0"},
	{Path: "a.example/mod"},
}

func errorFixtureCause(code int) error {
	plain := errors.New("failure: é\nline")
	invalid := &module.InvalidVersionError{Version: "v1.0.0", Err: plain}
	pseudo := &module.InvalidVersionError{Version: "v2.0.0", Pseudo: true, Err: plain}
	switch code {
	case 0:
		return nil
	case 1:
		return plain
	case 2:
		return &module.ModuleError{Path: "a.example/mod", Version: "v1.0.0", Err: plain}
	case 3:
		return &module.ModuleError{Path: "a.example/mod", Err: plain}
	case 4:
		return &module.ModuleError{Path: "a.example/mod", Version: "v2.0.0", Err: invalid}
	case 5:
		return &module.ModuleError{Path: "a.example/mod", Version: "v1.0.0", Err: pseudo}
	case 6:
		return fmt.Errorf("wrapper: %w", &module.ModuleError{Path: "a.example/mod", Version: "v1.0.0", Err: plain})
	default:
		return invalid
	}
}

func errorFixturePanic(call func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	call()
	return
}

func errorFixtureModule(m module.Version) string {
	return fmt.Sprintf("%x:%x", m.Path, m.Version)
}

func exerciseBuildError(t *testing.T, rows *strings.Builder, mode, causeCode int, ids []int) {
	t.Helper()
	cause := errorFixtureCause(causeCode)
	path := make([]module.Version, len(ids))
	fmt.Fprintf(rows, "0 %d %d %d", mode, causeCode, len(ids))
	for i, id := range ids {
		path[i] = errorFixtureModules[id]
		fmt.Fprintf(rows, " %d", id)
	}
	var calls int
	var changed func(module.Version, module.Version) bool
	if mode >= 0 {
		changed = func(a, b module.Version) bool {
			if calls+1 >= len(path) || path[calls] != a || path[calls+1] != b {
				t.Fatalf("unexpected predicate arguments %v,%v", a, b)
			}
			result := mode&(1<<calls) != 0
			calls++
			return result
		}
	}
	var got *BuildListError
	if mode == -2 {
		got = &BuildListError{Err: cause}
	} else if errorFixturePanic(func() { got = NewBuildListError(cause, path, changed) }) {
		if len(path) != 0 {
			t.Fatal("NewBuildListError panicked for a nonempty path")
		}
		fmt.Fprintln(rows, "|new-panic")
		return
	}
	if got == nil || mode != -2 && len(path) == 0 {
		t.Fatal("NewBuildListError did not enforce its nonempty path")
	}
	if len(got.stack) != len(path) || got.Unwrap() != cause {
		t.Fatal("unexpected stack length or wrapped error identity")
	}
	if mode >= 0 && calls != len(path)-1 {
		t.Fatalf("constructor called predicate %d times, want %d", calls, len(path)-1)
	}
	owner := module.Version{}
	if len(path) > 0 {
		owner = path[len(path)-1]
	}
	if got.Module() != owner {
		t.Fatalf("Module()=%v want %v", got.Module(), owner)
	}
	var chain []string
	var visible int
	for i, entry := range got.stack {
		var reason string
		if i+1 < len(path) {
			reason = "requires"
			if mode >= 0 && mode&(1<<i) != 0 {
				reason = "updating to"
			}
		}
		if entry.m != path[i] || entry.nextReason != reason {
			t.Fatalf("stack[%d]=%+v, want %v %q", i, entry, path[i], reason)
		}
		if visible == i && path[i].Version == "" {
			visible++
		}
		chain = append(chain, fmt.Sprintf("%s:%x", errorFixtureModule(entry.m), entry.nextReason))
	}
	var message string
	raised := errorFixturePanic(func() { message = got.Error() })
	if raised != (visible == len(path) && cause == nil) {
		t.Fatalf("unexpected Error panic=%t cause=%v path=%v", raised, cause, path)
	}
	if !raised {
		var want strings.Builder
		if visible == len(path) {
			want.WriteString(cause.Error())
		} else {
			for i := visible; i+1 < len(path); i++ {
				fmt.Fprintf(&want, "%s %s\n\t", path[i], got.stack[i].nextReason)
			}
			switch specific := cause.(type) {
			case *module.ModuleError:
				actual := module.Version{Path: specific.Path, Version: specific.Version}
				if invalid, ok := specific.Err.(*module.InvalidVersionError); ok {
					actual.Version = invalid.Version
				}
				if actual == owner {
					want.WriteString(specific.Error())
				} else {
					fmt.Fprintf(&want, "%s (replaced by %s): %v", owner, actual, specific.Err)
				}
			default:
				fmt.Fprint(&want, module.VersionError(owner, cause))
			}
		}
		if message != want.String() {
			t.Fatalf("Error=%q, want %q", message, want.String())
		}
	}
	underlying := "-"
	if cause != nil {
		underlying = fmt.Sprintf("%x", cause.Error())
	}
	formatted := "panic"
	if !raised {
		formatted = fmt.Sprintf("%x", message)
	}
	fmt.Fprintf(rows, "|%s %s [%s] %d %s\n", errorFixtureModule(got.Module()), underlying, strings.Join(chain, ","), calls, formatted)
}

var errTestDelegate = errors.New("delegated error")

type fixtureRequirements struct {
	list   []module.Version
	err    error
	called []module.Version
}

func (r *fixtureRequirements) Required(m module.Version) ([]module.Version, error) {
	r.called = append(r.called, m)
	return r.list, r.err
}
func (*fixtureRequirements) Max(_, _, _ string) string { panic("Required must not compare versions") }

func overrideFixtureList(count int) []module.Version {
	if count < 0 {
		return nil
	}
	return slices.Clone(errorFixtureModules[2 : 2+count])
}

func exerciseOverride(t *testing.T, rows *strings.Builder, target, query, own, delegate, fail int) {
	t.Helper()
	provider := &fixtureRequirements{list: overrideFixtureList(delegate)}
	if fail == 1 {
		provider.err = errTestDelegate
	}
	r := override{target: errorFixtureModules[target], list: overrideFixtureList(own), Reqs: provider}
	got, err := r.Required(errorFixtureModules[query])
	want, wantErr, calls := r.list, error(nil), 0
	if target != query {
		want, wantErr, calls = provider.list, provider.err, 1
	}
	if (got == nil) != (want == nil) || !slices.Equal(got, want) || (len(got) > 0 && &got[0] != &want[0]) ||
		err != wantErr || len(provider.called) != calls || (calls != 0 && provider.called[0] != errorFixtureModules[query]) {
		t.Fatalf("Required(%v)=%v,%v; want %v,%v and %d delegated calls", errorFixtureModules[query], got, err, want, wantErr, calls)
	}
	text := "-"
	if got != nil {
		entries := make([]string, len(got))
		for i, m := range got {
			entries[i] = errorFixtureModule(m)
		}
		text = "[" + strings.Join(entries, ",") + "]"
	}
	failed := 0
	if err != nil {
		failed = 1
	}
	fmt.Fprintf(rows, "1 %d %d %d %d %d|%s %d %d\n", target, query, own, delegate, fail, text, failed, len(provider.called))
}

func TestGoLeanMVSErrorOverride(t *testing.T) {
	var rows strings.Builder
	errors, overrides := 0, 0
	for cause := range 8 {
		exerciseBuildError(t, &rows, -2, cause, nil)
		errors++
		for length := 0; length <= 3; length++ {
			ids := make([]int, length)
			var visit func(int)
			visit = func(at int) {
				if at == length {
					for mode := -1; mode < 1<<max(0, length-1); mode++ {
						exerciseBuildError(t, &rows, mode, cause, ids)
						errors++
					}
					return
				}
				for id := range errorFixtureModules {
					ids[at] = id
					visit(at + 1)
				}
			}
			visit(0)
		}
	}
	for target := range errorFixtureModules {
		for query := range errorFixtureModules {
			for own := -1; own <= 2; own++ {
				for delegated := -1; delegated <= 2; delegated++ {
					for fail := range 2 {
						exerciseOverride(t, &rows, target, query, own, delegated, fail)
						overrides++
					}
				}
			}
		}
	}
	t.Logf("%d build-list error profiles and %d override profiles", errors, overrides)
	if err := os.WriteFile(os.Getenv("GOLEAN_MVS_ERROR_OVERRIDE"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
