import GoLean.Cmd.Go.Internal.Mvs.GraphState

namespace GoLean.Cmd.Go.Internal.Mvs

private def distinctPaths (roots : List Mod) : List Nat :=
  roots.foldl (fun order root => if order.contains root.path then order else order ++ [root.path]) []

/-- Go 1.27.0 cmd/go/internal/mvs/graph.go:116–146. Path IDs preserve lexical order. -/
def graphBuildList (g : GraphState) : List Mod :=
  let paths := distinctPaths (g.roots.getD [])
  let head := paths.filterMap fun path =>
    let version := graphSelected g path
    if version = 0 then none else some ⟨path, version⟩
  let tail := (g.selected.filter fun row => !paths.contains row.1).mergeSort (fun a b => a.1 ≤ b.1)
  head ++ tail.map fun (p,v) => ⟨p,v⟩

private def requirements (g : GraphState) (m : Mod) : List Mod :=
  (graphRequiredBy g m).1.getD []

private def walk (g : GraphState) : Nat → List Mod → List Mod → List Mod
  | 0, _, _ => []
  | _ + 1, [], _ => []
  | fuel + 1, node :: queue, seen =>
    let (next, added) := (requirements g node).foldl (fun (q, visited) child =>
      if child.version = 0 || visited.contains child then (q, visited)
      else (q ++ [child], child :: visited)) (queue, seen)
    node :: walk g fuel next added

/-- Go 1.27.0 cmd/go/internal/mvs/graph.go:151–175. Duplicate root occurrences
are initially queued, but subsequent discoveries are deduplicated. -/
def graphWalkBreadthFirst (g : GraphState) : List Mod :=
  let roots := (g.roots.getD []).filter fun m => m.version != 0
  walk g (roots.length + g.reachable.length) roots roots

private def findPath (g : GraphState) (predicate : Mod → Bool) :
    Nat → List (Mod × List Mod) → List Mod → List Mod × Option (List Mod)
  | 0, _, _ => ([], none)
  | _ + 1, [], _ => ([], none)
  | fuel + 1, (node, ancestors) :: queue, seen =>
    let path := node :: ancestors
    if predicate node then ([node], some path.reverse)
    else
      let (next, added) := (requirements g node).foldl (fun (q, visited) child =>
        if visited.contains child then (q, visited)
        else (q ++ [(child, path)], child :: visited)) (queue, seen)
      let (tested, result) := findPath g predicate fuel next added
      (node :: tested, result)

/-- Go 1.27.0 cmd/go/internal/mvs/graph.go:180–219. A queued path represents
the same predecessor chain as firstRequires. Unlike Walk, this includes none. -/
def graphFindPath (g : GraphState) (predicate : Mod → Bool) : List Mod × Option (List Mod) :=
  let roots := g.roots.getD []
  findPath g predicate (roots.length + g.reachable.length)
    (roots.map fun m => (m, [])) roots

theorem graphBuildList_noSelected (g : GraphState) (h : g.selected = []) :
    graphBuildList g = [] := by
  simp [graphBuildList, graphSelected, h]

theorem graphWalkBreadthFirst_empty (g : GraphState) (h : g.roots = none) :
    graphWalkBreadthFirst g = [] := by
  simp [graphWalkBreadthFirst, h]
  cases g.reachable.length <;> rfl

theorem graphWalkBreadthFirst_duplicateRoot :
    graphWalkBreadthFirst ⟨some [⟨0, 1⟩, ⟨0, 1⟩], [⟨0, 1⟩], [], [(0, 1)], []⟩ =
      [⟨0, 1⟩, ⟨0, 1⟩] := rfl

theorem graphFindPath_empty (g : GraphState) (predicate : Mod → Bool) (h : g.roots = none) :
    graphFindPath g predicate = ([], none) := by
  simp [graphFindPath, h]
  cases g.reachable.length <;> rfl

end GoLean.Cmd.Go.Internal.Mvs
