package mvs

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/mod/module"
)

var graphPaths = []string{"a.example/mod", "b.example/mod", "c.example/mod", "absent.example/mod"}
var graphVersions = []string{"none", "v1.0.0", "v1.1.0"}
var graphGuard = module.Version{Path: "guard.example/mod", Version: "v1.0.0"}

func graphModule(id int) module.Version {
	return module.Version{Path: graphPaths[id/3], Version: graphVersions[id%3]}
}

func graphID(m module.Version) int {
	return 3*slices.Index(graphPaths, m.Path) + slices.Index(graphVersions, m.Version)
}

type graphList struct{ count, first, second int }

func (list graphList) slice() []module.Version {
	if list.count < 0 {
		return nil
	}
	backing := []module.Version{graphModule(list.first), graphModule(list.second), graphGuard}
	backing[list.count] = graphGuard
	return backing[:list.count]
}

type graphStep struct {
	parent int
	reqs   graphList
}

type graphProfile struct {
	mode  int
	roots graphList
	steps [3]graphStep
}

func graphRank(mode, p, v int) int {
	switch {
	case v == 0:
		return 0
	case mode == 1 && p == 1:
		return 3 - v
	case mode == 2 && p == 2:
		return 1
	default:
		return v
	}
}

func graphMods(mods []module.Version) string {
	if mods == nil {
		return "-"
	}
	var out strings.Builder
	out.WriteByte('[')
	for i, m := range mods {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteString(strconv.Itoa(graphID(m)))
	}
	out.WriteByte(']')
	return out.String()
}

func graphTryRequire(g *Graph, parent module.Version, reqs []module.Version) (panicMsg string) {
	defer func() {
		if p := recover(); p != nil {
			panicMsg = fmt.Sprint(p)
		}
	}()
	g.Require(parent, reqs)
	return ""
}

func (profile graphProfile) run(t *testing.T, rows *strings.Builder) {
	t.Helper()
	roots := profile.roots.slice()
	var compared []string
	g := NewGraph(func(path, a, b string) int {
		p, v1, v2 := slices.Index(graphPaths, path), slices.Index(graphVersions, a), slices.Index(graphVersions, b)
		compared = append(compared, fmt.Sprintf("%d:%d:%d", p, v1, v2))
		return graphRank(profile.mode, p, v1) - graphRank(profile.mode, p, v2)
	}, roots)
	if cap(g.roots) != len(roots) || (g.roots == nil) != (roots == nil) || !slices.Equal(g.roots, roots) {
		t.Fatal("NewGraph did not preserve the clipped root list")
	}
	reachable := [9]bool{}
	required := [9][]module.Version{}
	known := [9]bool{}
	seen := slices.Clone(roots)
	for _, m := range roots {
		reachable[graphID(m)] = true
	}
	describe := func() string {
		var selected [4]int
		for _, m := range seen {
			p, v := graphID(m)/3, graphID(m)%3
			if graphRank(profile.mode, p, v) > graphRank(profile.mode, p, selected[p]) {
				selected[p] = v
			}
		}
		var picks []string
		for id, path := range graphPaths {
			got := g.Selected(path)
			if want := graphVersions[selected[id]]; got != want {
				t.Fatalf("Selected(%q) = %q, want %q", path, got, want)
			}
			picks = append(picks, strconv.Itoa(slices.Index(graphVersions, got)))
		}
		var reqResults []string
		for id := range known {
			reqs, ok := g.RequiredBy(graphModule(id))
			want := required[id]
			if ok != known[id] || (reqs == nil) != (want == nil) || !slices.Equal(reqs, want) || cap(reqs) != len(reqs) {
				t.Fatalf("RequiredBy(%v) = %v (nil=%t cap=%d),%t, want %v (nil=%t),%t",
					graphModule(id), reqs, reqs == nil, cap(reqs), ok, want, want == nil, known[id])
			}
			result := "?"
			if ok {
				result = graphMods(reqs)
				if want != nil {
					extra := append(reqs, graphModule(0))
					if want[:len(want)+1][len(want)] != graphGuard || extra[len(reqs)] != graphModule(0) {
						t.Fatal("append through RequiredBy changed the original spare storage")
					}
				}
			}
			reqResults = append(reqResults, result)
		}
		return strings.Join([]string{graphMods(g.roots), strings.Join(picks, ","), strings.Join(reqResults, ","), strings.Join(compared, ",")}, "/")
	}
	fmt.Fprintf(rows, "%d %d %d %d", profile.mode, profile.roots.count, profile.roots.first, profile.roots.second)
	results := []string{describe()}
	for _, step := range profile.steps {
		reqs := step.reqs.slice()
		parent := graphModule(step.parent)
		compared = compared[:0]
		got := graphTryRequire(g, parent, reqs)
		status, want := "ok", ""
		switch {
		case !reachable[step.parent]:
			status, want = "unreachable", fmt.Sprintf("%v is not reachable from any root", parent)
		case known[step.parent]:
			status, want = "duplicate", fmt.Sprintf("requirements of %v have already been set", parent)
		default:
			known[step.parent], required[step.parent] = true, reqs
			seen = append(seen, reqs...)
			for _, m := range reqs {
				reachable[graphID(m)] = true
			}
		}
		if got != want {
			t.Fatalf("Require(%v,%v) panic = %q, want %q", parent, reqs, got, want)
		}
		results = append(results, status+":"+describe())
		fmt.Fprintf(rows, " %d %d %d %d", step.parent, step.reqs.count, step.reqs.first, step.reqs.second)
	}
	fmt.Fprintf(rows, "|%s\n", strings.Join(results, ";"))
}

func TestGoLeanMVSGraphState(t *testing.T) {
	var rows strings.Builder
	count := 0
	for mode := range 3 {
		for a := range 9 {
			for b := range 9 {
				for _, countRoots := range []int{-1, 0, 1, 2} {
					profile := graphProfile{mode: mode, roots: graphList{countRoots, a, b}, steps: [3]graphStep{
						{a, graphList{2, b, (b + 1) % 9}},
						{b, graphList{a%4 - 1, (a + 4) % 9, a}},
						{a, graphList{0, 0, 0}},
					}}
					profile.run(t, &rows)
					count++
				}
			}
		}
	}
	t.Logf("%d deterministic graph profiles", count)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		nextList := func() graphList { return graphList{rng.IntN(4) - 1, rng.IntN(9), rng.IntN(9)} }
		for range 17_000 {
			p := graphProfile{mode: rng.IntN(3), roots: nextList()}
			for i := range p.steps {
				p.steps[i] = graphStep{rng.IntN(9), nextList()}
			}
			if p.roots.count > 0 && rng.IntN(2) == 0 {
				p.steps[0].parent = p.roots.first
			}
			if p.steps[0].reqs.count > 0 && rng.IntN(2) == 0 {
				p.steps[1].parent = p.steps[0].reqs.first
			}
			p.run(t, &rows)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_MVS_GRAPH_STATE"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
