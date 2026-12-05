import GoLean.Go.Doc.CollectEmbeddedMethods
import GoLean.Go.Doc.RemoveAnonymousField

namespace GoLean.Go.Doc

structure MethodSetType where
  id : Nat
  name : List Nat
  isStruct : Bool

structure MethodSetsState where
  methods : Nat → Option AddMethods
  interfaces : Nat → Option RemoveInterface
  fresh : Nat

structure MethodSetsResult where
  panicked : Bool
  state : MethodSetsState

private def collectType (graph : Array EmbeddedNode) (result : MethodSetsResult)
    (entry : MethodSetType) : MethodSetsResult :=
  if result.panicked || !entry.isStruct then result else
    let state := result.state
    let collected := collectEmbeddedMethods graph entry.id entry.name false 1
      ⟨state.methods entry.id, some (fun _ => none), state.fresh⟩
    ⟨collected.panicked, {state with
      methods := fun id => if id = entry.id then collected.state.methods else state.methods id,
      fresh := collected.state.fresh}⟩

private def removeInterfaceField (name : String) (result : MethodSetsResult)
    (id : Nat) : MethodSetsResult :=
  if result.panicked then result else
    let (panicked, entry) := removeAnonymousField name (result.state.interfaces id)
    ⟨panicked, {result.state with interfaces := fun key =>
      if key = id then entry else result.state.interfaces key}⟩

private def removeShadowed (result : MethodSetsResult)
    (edit : String × List Nat) : MethodSetsResult :=
  edit.2.foldl (removeInterfaceField edit.1) result

/-- Go 1.27.0, src/go/doc/reader.go:756–773. Project the map ranges to
    explicit enumerations. Struct-only promotion precedes all interface
    edits, and each promotion starts with a fresh empty visited map.
    The graph contains the level-zero inputs used by the promotion pass:
    successful receiver rewrites produce positive levels, so they cannot
    become fresh top-level candidates for another struct. -/
def computeMethodSets (graph : Array EmbeddedNode) (types : List MethodSetType)
    (shadowed : List (String × List Nat)) (state : MethodSetsState) : MethodSetsResult :=
  let promoted := types.foldl (collectType graph) ⟨false, state⟩
  shadowed.foldl removeShadowed promoted

private theorem collectStructs (graph : Array EmbeddedNode) (types : List MethodSetType)
    (start : MethodSetsResult) :
    types.foldl (collectType graph) start =
      (types.filter MethodSetType.isStruct).foldl (collectType graph) start := by
  induction types generalizing start with
  | nil => rfl
  | cons entry rest ih =>
    cases h : entry.isStruct <;> simp [h, List.foldl_cons, collectType, ih]

private theorem removeFlat (edits : List (String × List Nat)) (start : MethodSetsResult) :
    edits.foldl removeShadowed start =
      (edits.flatMap (fun edit => edit.2.map fun id => (edit.1, id))).foldl
        (fun result key => removeInterfaceField key.1 result key.2) start := by
  induction edits generalizing start with
  | nil => rfl
  | cons edit rest ih =>
    simp [removeShadowed, List.foldl_cons, List.foldl_append, List.foldl_map, ih]

theorem computeMethodSets_schedule (graph : Array EmbeddedNode) (types : List MethodSetType)
    (edits : List (String × List Nat)) (state : MethodSetsState) :
    computeMethodSets graph types edits state =
      (edits.flatMap (fun edit => edit.2.map fun id => (edit.1, id))).foldl
        (fun result key => removeInterfaceField key.1 result key.2)
        ((types.filter MethodSetType.isStruct).foldl (collectType graph) ⟨false, state⟩) := by
  rw [computeMethodSets, collectStructs, removeFlat]

theorem computeMethodSets_struct (graph : Array EmbeddedNode) (entry : MethodSetType)
    (state : MethodSetsState) (isStruct : entry.isStruct = true) :
    let collected := collectEmbeddedMethods graph entry.id entry.name false 1
      ⟨state.methods entry.id, some (fun _ => none), state.fresh⟩
    computeMethodSets graph [entry] [] state =
      ⟨collected.panicked, {state with
        methods := fun id => if id = entry.id then collected.state.methods else state.methods id,
        fresh := collected.state.fresh}⟩ := by
  simp [computeMethodSets, collectType, isStruct]

theorem computeMethodSets_field (graph : Array EmbeddedNode) (name : String) (id : Nat)
    (state : MethodSetsState) :
    let (failed, entry) := removeAnonymousField name (state.interfaces id)
    computeMethodSets graph [] [(name, [id])] state =
      ⟨failed, {state with interfaces := fun key => if key = id then entry else state.interfaces key}⟩ :=
  rfl

private theorem remainingRemovalsAfterPanic (targets : List (String × Nat))
    (start : MethodSetsResult) (failed : start.panicked = true) :
    targets.foldl (fun result key => removeInterfaceField key.1 result key.2) start = start := by
  induction targets with
  | nil => rfl
  | cons target rest ih => simpa [List.foldl_cons, removeInterfaceField, failed] using ih

theorem computeMethodSets_promotionPanic (graph : Array EmbeddedNode) (types : List MethodSetType)
    (edits : List (String × List Nat)) (state : MethodSetsState)
    (failed : ((types.filter MethodSetType.isStruct).foldl (collectType graph)
      ⟨false, state⟩).panicked = true) :
    computeMethodSets graph types edits state =
      (types.filter MethodSetType.isStruct).foldl (collectType graph) ⟨false, state⟩ := by
  rw [computeMethodSets_schedule]
  exact remainingRemovalsAfterPanic _ _ failed

end GoLean.Go.Doc
