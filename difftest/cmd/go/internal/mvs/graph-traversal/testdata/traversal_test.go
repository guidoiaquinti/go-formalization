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

var traversalPaths = []string{"a.example/one", "b.example/two", "c.example/three", "d.example/four"}
var traversalVersions = []string{"none", "v1.0.0", "v1.1.0"}

func traversalModule(id int) module.Version {
	return module.Version{Path: traversalPaths[id/3], Version: traversalVersions[id%3]}
}

func traversalID(m module.Version) int {
	return slices.Index(traversalPaths, m.Path)*3 + slices.Index(traversalVersions, m.Version)
}

func traversalCompare(_ string, a, b string) int {
	return slices.Index(traversalVersions, a) - slices.Index(traversalVersions, b)
}

func traversalModules(ids []int) []module.Version {
	entries := make([]module.Version, len(ids))
	for i, id := range ids {
		entries[i] = traversalModule(id)
	}
	return entries
}

func showTraversal(ids []int) string {
	var out strings.Builder
	out.WriteByte('[')
	for i, id := range ids {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteString(strconv.Itoa(id))
	}
	out.WriteByte(']')
	return out.String()
}

type traversalGraph struct {
	roots        []int
	requirements [12][]int
}

func (graph traversalGraph) expectedBuild(reached [12]bool) []int {
	var selected [4]int
	for id, on := range reached {
		if on {
			selected[id/3] = max(selected[id/3], id%3)
		}
	}
	var out []int
	paths := make([]int, 0, 4)
	for _, id := range graph.roots {
		if !slices.Contains(paths, id/3) {
			paths = append(paths, id/3)
		}
	}
	for i := range selected {
		if !slices.Contains(paths, i) {
			paths = append(paths, i)
		}
	}
	for _, path := range paths {
		if version := selected[path]; version != 0 {
			out = append(out, path*3+version)
		}
	}
	return out
}

func (graph traversalGraph) expectedTraversal(includeNone bool, mask int) ([]int, []int) {
	var seen [12]bool
	var frontier [][]int
	for _, root := range graph.roots {
		if includeNone || root%3 != 0 {
			frontier = append(frontier, []int{root})
			seen[root] = true
		}
	}
	var visited []int
	for len(frontier) > 0 {
		var following [][]int
		for _, path := range frontier {
			end := path[len(path)-1]
			visited = append(visited, end)
			if mask&(1<<end) != 0 {
				return visited, path
			}
			for _, child := range graph.requirements[end] {
				if !seen[child] && (includeNone || child%3 != 0) {
					seen[child] = true
					following = append(following, append(slices.Clone(path), child))
				}
			}
		}
		frontier = following
	}
	return visited, nil
}

func (graph traversalGraph) run(t *testing.T, rows *strings.Builder, mask int) {
	t.Helper()
	g := NewGraph(traversalCompare, traversalModules(graph.roots))
	fmt.Fprintf(rows, "%d %d", mask, len(graph.roots))
	ids := append([]int(nil), graph.roots...)
	for _, root := range ids {
		fmt.Fprintf(rows, " %d", root)
	}
	var reached [12]bool
	for i := 0; i < len(ids); i++ {
		id := ids[i]
		if reached[id] {
			continue
		}
		reached[id] = true
		reqs := graph.requirements[id]
		g.Require(traversalModule(id), traversalModules(reqs))
		fmt.Fprintf(rows, " %d %d", id, len(reqs))
		for _, child := range reqs {
			fmt.Fprintf(rows, " %d", child)
		}
		ids = append(ids, reqs...)
	}
	gotBuild := g.BuildList()
	build := make([]int, len(gotBuild))
	for i, m := range gotBuild {
		build[i] = traversalID(m)
	}
	mockExpectedBuild := graph.expectedBuild(reached)
	if !slices.Equal(build, mockExpectedBuild) || (gotBuild == nil) != (mockExpectedBuild == nil) {
		t.Fatalf("BuildList=%v, want %v", build, mockExpectedBuild)
	}
	var walk, tested, path []int
	g.WalkBreadthFirst(func(m module.Version) { walk = append(walk, traversalID(m)) })
	gotPath := g.FindPath(func(m module.Version) bool {
		id := traversalID(m)
		tested = append(tested, id)
		return mask&(1<<id) != 0
	})
	for _, m := range gotPath {
		path = append(path, traversalID(m))
	}
	expectedWalk, _ := graph.expectedTraversal(false, 0)
	expectedTested, expectedPath := graph.expectedTraversal(true, mask)
	if !slices.Equal(walk, expectedWalk) || !slices.Equal(tested, expectedTested) ||
		!slices.Equal(path, expectedPath) || (gotPath == nil) != (expectedPath == nil) {
		t.Fatalf("roots=%v mask=%d: walk=%v tested=%v path=%v, want %v %v %v",
			graph.roots, mask, walk, tested, path, expectedWalk, expectedTested, expectedPath)
	}
	buildText, pathText := "-", "-"
	if gotBuild != nil {
		buildText = showTraversal(build)
	}
	if gotPath != nil {
		pathText = showTraversal(path)
	}
	fmt.Fprintf(rows, "|%s %s %s %s\n", buildText, showTraversal(walk), showTraversal(tested), pathText)
}

func TestGoLeanMVSGraphTraversal(t *testing.T) {
	t.Run("DuplicateRootContractReplay", func(t *testing.T) {
		root := traversalModule(1)
		g := NewGraph(traversalCompare, []module.Version{root, root})
		var visits []module.Version
		g.WalkBreadthFirst(func(m module.Version) { visits = append(visits, m) })
		// The documented expectation is exactly one callback for this module.
		// Replay the two observed callbacks so a fix triggers review.
		if !slices.Equal(visits, []module.Version{root, root}) {
			t.Fatalf("pinned disagreement changed: visited %v", visits)
		}
	})
	var rows strings.Builder
	var boundary int
	for root := range 12 {
		for _, roots := range [][]int{nil, {root}, {root, root}, {(root + 6) % 12, root}, {root, (root + 1) % 12}} {
			g := traversalGraph{roots: roots}
			g.requirements[root] = []int{(root + 4) % 12, (root + 7) % 12, (root + 4) % 12}
			g.requirements[(root+4)%12] = []int{(root + 9) % 12, root}
			g.requirements[(root+7)%12] = []int{(root + 9) % 12}
			g.requirements[(root+9)%12] = []int{root}
			for _, mask := range []int{0, 1 << root, 1 << ((root + 4) % 12), 1 << ((root + 9) % 12), 1<<((root+4)%12) | 1<<((root+7)%12), 4095} {
				g.run(t, &rows, mask)
				boundary++
			}
		}
	}
	t.Logf("%d deterministic profiles and duplicate root contract replay", boundary)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		next := func(n int) []int {
			out := make([]int, rng.IntN(n+1))
			for i := range out {
				out[i] = rng.IntN(12)
			}
			return out
		}
		for range 17_000 {
			g := traversalGraph{roots: next(5)}
			for i := range g.requirements {
				g.requirements[i] = next(4)
			}
			mask := 0
			switch rng.IntN(4) {
			case 1:
				mask = 1 << rng.IntN(12)
			case 2:
				mask = (1 << rng.IntN(12)) | (1 << rng.IntN(12))
			case 3:
				mask = rng.IntN(4096)
			}
			g.run(t, &rows, mask)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_MVS_GRAPH_TRAVERSAL"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
