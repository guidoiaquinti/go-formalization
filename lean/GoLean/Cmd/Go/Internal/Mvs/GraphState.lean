namespace GoLean.Cmd.Go.Internal.Mvs

structure Mod where
  path : Nat
  version : Nat
  deriving BEq, DecidableEq

abbrev Compare := Nat → Nat → Nat → Int

structure GraphState where
  roots : Option (List Mod)
  reachable : List Mod
  required : List (Mod × Option (List Mod))
  selected : List (Nat × Nat)
  compared : List (Nat × Nat × Nat)

def graphSelected (g : GraphState) (path : Nat) : Nat :=
  (g.selected.lookup path).getD 0

def graphRequiredBy (g : GraphState) (m : Mod) : Option (List Mod) × Bool :=
  match g.required.lookup m with
  | none => (none, false)
  | some reqs => (reqs, true)

private def consider (cmp : Compare) (g : GraphState) (m : Mod) : GraphState :=
  let current := graphSelected g m.path
  let selected := if cmp m.path current m.version < 0 then
    (m.path, m.version) :: g.selected.filter (fun pair => pair.1 != m.path)
    else g.selected
  let reachable := if g.reachable.contains m then g.reachable else m :: g.reachable
  { g with reachable, selected, compared := g.compared ++ [(m.path, current, m.version)] }

/-- Go 1.27.0 cmd/go/internal/mvs/graph.go:33–49. An absent slice represents nil. -/
def newGraph (cmp : Compare) (roots : Option (List Mod)) : GraphState :=
  (roots.getD []).foldl (consider cmp) ⟨roots, [], [], [], []⟩

/-- Go 1.27.0 cmd/go/internal/mvs/graph.go:60–89. Panic results preserve state. -/
def graphRequire (cmp : Compare) (g : GraphState) (m : Mod) (reqs : Option (List Mod)) :
    String × GraphState :=
  if !g.reachable.contains m then ("unreachable", g)
  else if (graphRequiredBy g m).2 then ("duplicate", g)
  else
    let updated := {g with required := (m, reqs) :: g.required}
    ("ok", (reqs.getD []).foldl (consider cmp) updated)

theorem newGraph_noRequirements (cmp : Compare) (roots : Option (List Mod)) :
    (newGraph cmp roots).required = [] := by
  let rec loop (mods : List Mod) (state : GraphState) :
      (mods.foldl (consider cmp) state).required = state.required := by
    cases mods with
    | nil => rfl
    | cons hd tl => exact loop tl (consider cmp state hd)
  exact loop (roots.getD []) ⟨roots, [], [], [], []⟩

theorem graphRequire_unreachable (cmp : Compare) (g : GraphState) (m : Mod)
    (reqs : Option (List Mod)) (h : g.reachable.contains m = false) :
    graphRequire cmp g m reqs = ("unreachable", g) := by
  simp [graphRequire, h]

theorem graphRequiredBy_empty (g : GraphState) (m : Mod) (h : g.required = []) :
    graphRequiredBy g m = (none, false) := by simp [graphRequiredBy, h]

theorem graphSelected_empty (g : GraphState) (path : Nat) (h : g.selected = []) :
    graphSelected g path = 0 := by simp [graphSelected, h]

end GoLean.Cmd.Go.Internal.Mvs
