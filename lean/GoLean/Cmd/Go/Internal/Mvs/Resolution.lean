import GoLean.Cmd.Go.Internal.Mvs.GraphTraversal

namespace GoLean.Cmd.Go.Internal.Mvs

structure ResolutionError where
  cause : Nat
  stack : List (Mod × Bool) := []

structure Requirements where
  compare : Compare
  required : Mod → List Mod × Nat
  upgrade : Mod → Mod × Nat
  previous : Mod → Mod × Nat
  size : Nat

private structure Work where
  graph : GraphState
  errors : List (Mod × Nat) := []
  upgraded : List (Mod × Mod) := []

private def explore (reqs : Requirements) (up : Mod → Mod × Nat) :
    Nat → Work → List Mod → List Mod → Work
  | 0, work, _, _ => work
  | _ + 1, work, [], _ => work
  | fuel + 1, work, node :: queue, seen =>
    if seen.contains node then explore reqs up fuel work queue seen
    else
      let (deps, err) := if node.version = 0 then ([], 0) else reqs.required node
      let (chosen, upgradeErr) := up node
      let next := if upgradeErr = 0 then chosen else node
      let problem := if err = 0 then upgradeErr else err
      let edges := if next == node then deps else next :: deps
      let (_, graph) := graphRequire reqs.compare work.graph node (some edges)
      let errors := if problem = 0 then work.errors else (node, problem) :: work.errors
      let upgraded := if next == node then work.upgraded else (node, next) :: work.upgraded
      explore reqs up fuel ⟨graph, errors, upgraded⟩ (queue ++ edges) (node :: seen)

private def markPath (upgrades : List (Mod × Mod)) : List Mod → List (Mod × Bool)
  | left :: right :: tail => (left, upgrades.lookup left == some right) :: markPath upgrades (right :: tail)
  | [last] => [(last, false)]
  | [] => []

/-- Go 1.27.0 mvs.go:94–182. Callback outcomes are fixed per module, so
the parallel graph exploration is modeled by a sequential work queue. -/
def buildList (targets : List Mod) (reqs : Requirements) (up : Mod → Mod × Nat) :
    Except ResolutionError (List Mod) :=
  if targets.isEmpty then .ok [] else
  let work := explore reqs up (reqs.size * (reqs.size + 1) + targets.length)
    ⟨newGraph reqs.compare (some targets), [], []⟩ targets []
  let (_, path) := graphFindPath work.graph (fun m => (work.errors.lookup m).isSome)
  match path with
  | none => .ok (graphBuildList work.graph)
  | some nodes =>
    let cause := (nodes.getLast?.bind (fun node => work.errors.lookup node)).getD 0
    .error ⟨cause, markPath work.upgraded nodes⟩

def publicBuildList (targets : List Mod) (reqs : Requirements) :
    Except ResolutionError (List Mod) :=
  buildList targets reqs (fun m => (m, 0))

def upgradeAll (target : Mod) (reqs : Requirements) : Except ResolutionError (List Mod) :=
  buildList [target] reqs (fun m => if m.path = target.path then (target, 0) else reqs.upgrade m)

private def overrideTarget (reqs : Requirements) (target : Mod) (deps : List Mod) : Requirements :=
  {reqs with required := fun m => if m == target then (deps, 0) else reqs.required m}

def upgrade (target : Mod) (reqs : Requirements) (choices : List Mod) :
    Except ResolutionError (List Mod) := do
  let (original, failure) := reqs.required target
  if failure ≠ 0 then throw ⟨failure, []⟩
  let extra := choices.filterMap fun m =>
    if original.any (fun n => n.path == m.path) then none else some ⟨m.path, 0⟩
  let overrides := choices.foldl (fun (map : List (Nat × Nat)) m =>
    let value := match map.lookup m.path with
      | none => m.version
      | some v => if reqs.compare m.path v m.version < 0 then m.version else v
    (m.path, value) :: map) []
  buildList [target] (overrideTarget reqs target (original ++ extra)) (fun m =>
    (⟨m.path, (overrides.lookup m.path).getD m.version⟩, 0))

theorem publicBuildList_empty (reqs : Requirements) :
    publicBuildList [] reqs = .ok [] := rfl

theorem buildList_empty (reqs : Requirements) (up : Mod → Mod × Nat) :
    buildList [] reqs up = .ok [] := rfl

theorem upgrade_initialError (target : Mod) (reqs : Requirements) (choices deps : List Mod)
    (cause : Nat) (h : reqs.required target = (deps, cause)) (nonzero : cause ≠ 0) :
    upgrade target reqs choices = .error ⟨cause, []⟩ := by
  unfold upgrade
  rw [h]
  simp [nonzero] <;> rfl

theorem upgradeAll_ignoresTargetCallback (target : Mod) (reqs : Requirements) :
    upgradeAll target reqs = buildList [target] reqs
      (fun m => if m.path = target.path then (target, 0) else reqs.upgrade m) := rfl

private structure Postorder where
  cache : List (Mod × List Mod)
  order : List Mod := []

private def afterDeps (reqs : Requirements) :
    Nat → Mod → Postorder → Except ResolutionError Postorder
  | 0, _, state => .ok state
  | fuel + 1, node, state => do
    if (state.cache.lookup node).isSome then return state
    let (deps, failure) := reqs.required node
    if failure ≠ 0 then throw ⟨failure, []⟩
    let marked := {state with cache := (node, deps) :: state.cache}
    let done ← deps.foldlM (fun acc child => afterDeps reqs fuel child acc) marked
    return {done with order := done.order ++ [node]}

private def markIncluded (cache : List (Mod × List Mod)) :
    Nat → Mod → List Mod → List Mod
  | 0, _, seen => seen
  | fuel + 1, node, seen =>
    if seen.contains node then seen
    else ((cache.lookup node).getD []).foldl (fun acc child =>
      markIncluded cache fuel child acc) (node :: seen)

/-- Go 1.27.0 mvs.go:187–270. Version ID four represents an empty version
for a base path missing from the selected build list. -/
def req (target : Mod) (base : List Nat) (reqs : Requirements) :
    Except ResolutionError (List Mod) := do
  let selected ← publicBuildList [target] reqs
  let versions := selected.map fun m => (m.path, m.version)
  let fuel := reqs.size + 1
  let ordered ← selected.foldlM (fun state m => afterDeps reqs fuel m state) ⟨[(target, [])], []⟩
  let (baseList, covered, _) := base.foldl (fun (out, covered, paths) path =>
    if paths.contains path then (out, covered, paths)
    else
      let node : Mod := ⟨path, (versions.lookup path).getD 4⟩
      (node :: out, markIncluded ordered.cache fuel node covered, path :: paths))
    (([], [], []) : List Mod × List Mod × List Nat)
  let (result, _) := ordered.order.reverse.foldl (fun (out, covered) node =>
    if versions.lookup node.path != some node.version || covered.contains node then (out, covered)
    else (node :: out, markIncluded ordered.cache fuel node covered)) (baseList, covered)
  return result.mergeSort (fun a b => a.path ≤ b.path)

private structure DowngradeState where
  added : List Mod := []
  excluded : List Mod := []
  reverseDeps : List (Mod × Mod) := []

private def exclude : Nat → Mod → DowngradeState → DowngradeState
  | 0, _, state => state
  | fuel + 1, node, state =>
    if state.excluded.contains node then state
    else state.reverseDeps.foldl (fun acc (child, parent) =>
      if child == node then exclude fuel parent acc else acc)
      {state with excluded := node :: state.excluded}

private def addCandidate (reqs : Requirements) (caps : List (Nat × Nat)) :
    Nat → Mod → DowngradeState → DowngradeState
  | 0, _, state => state
  | fuel + 1, node, state => Id.run do
    if state.added.contains node then return state
    let marked := {state with added := node :: state.added}
    let high := (caps.lookup node.path).any (fun bound => reqs.compare node.path node.version bound > 0)
    if high then return exclude (reqs.size + 1) node marked
    let (deps, failure) := reqs.required node
    if failure != 0 then return exclude (reqs.size + 1) node marked
    let mut next := marked
    for child in deps do
      next := addCandidate reqs caps fuel child next
      if next.excluded.contains child then return exclude (reqs.size + 1) node next
      next := {next with reverseDeps := (child, node) :: next.reverseDeps}
    return next

private def lowerCandidate (reqs : Requirements) (caps : List (Nat × Nat)) :
    Nat → Mod → DowngradeState → Except ResolutionError (Option Mod × DowngradeState)
  | 0, node, state => .ok (some node, state)
  | fuel + 1, node, state => do
    let checked := addCandidate reqs caps (reqs.size + 1) node state
    if !checked.excluded.contains node then return (some node, checked)
    let (prior, failure) := reqs.previous node
    if failure ≠ 0 then throw ⟨failure, []⟩
    let capped := match caps.lookup node.path with
      | some cap =>
        if reqs.compare node.path cap node.version < 0 && reqs.compare node.path prior.version cap < 0
        then {prior with version := cap} else prior
      | none => prior
    if capped.version = 0 then return (none, checked)
    lowerCandidate reqs caps fuel capped checked

/-- Go 1.27.0 mvs.go:327–474. A finite, descending version provider bounds
the search for lower candidates. -/
def downgrade (target : Mod) (reqs : Requirements) (choices : List Mod) :
    Except ResolutionError (List Mod) := do
  let original ← publicBuildList [target] reqs
  let modules := original.drop 1
  let caps := choices.foldl (fun (map : List (Nat × Nat)) m =>
    if (map.lookup m.path).any (fun v => reqs.compare m.path v m.version ≤ 0) then map
    else (m.path, m.version) :: map) (modules.map fun m => (m.path, m.version))
  let (candidates, _) ← modules.foldlM (fun (out, state) node => do
    let (found, next) ← lowerCandidate reqs caps (reqs.size + 1) node state
    return (out ++ found.toList, next)) (([target], {}) : List Mod × DowngradeState)
  let actual ← publicBuildList [target] (overrideTarget reqs target candidates)
  let versions := actual.map fun m => (m.path, m.version)
  let revised := modules.filterMap fun m => (versions.lookup m.path).map fun v => ⟨m.path, v⟩
  publicBuildList [target] (overrideTarget reqs target revised)

theorem req_buildFailure (target : Mod) (base : List Nat) (reqs : Requirements)
    (failure : ResolutionError) (h : publicBuildList [target] reqs = .error failure) :
    req target base reqs = .error failure := by
  unfold req
  rw [h]
  rfl

theorem downgrade_buildFailure (target : Mod) (choices : List Mod) (reqs : Requirements)
    (failure : ResolutionError) (h : publicBuildList [target] reqs = .error failure) :
    downgrade target reqs choices = .error failure := by
  unfold downgrade
  rw [h]
  rfl

end GoLean.Cmd.Go.Internal.Mvs
