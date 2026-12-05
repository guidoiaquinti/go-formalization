import Init.Data.List.Range

namespace GoLean.Container.LinkedList

/-- A valid list projected to its initialization bit and ordered identities
paired with payloads. -/
structure CopyList (Identity : Type) where
  initialized : Bool
  nodes : List (Identity × Int)

inductive CopySource where
  | absent
  | separate (state : CopyList Nat)
  | self

/-- Original and newly allocated identities occupy disjoint namespaces.
The source observation records a distinct list or indicates aliasing. -/
structure CopyResult where
  panicked : Bool
  destination : Option (CopyList (Sum Nat Nat))
  source : CopySource

private def copyBack : Nat → List α → List α → List α
  | n + 1, dest, entry :: remaining => copyBack n (dest ++ [entry]) remaining
  | _, dest, _ => dest

private def copyFront : Nat → List α → List α → List α
  | n + 1, dest, entry :: remaining => copyFront n (entry :: dest) remaining
  | _, dest, _ => dest

private def oldNodes (state : CopyList Nat) : List (Sum Nat Nat × Int) :=
  state.nodes.map fun (id, value) => (Sum.inl id, value)

/-- Name the new nodes by their final order within the copied segment.
For a front copy the traversal allocates them in reverse order. -/
private def freshNodes (state : CopyList Nat) : List (Sum Nat Nat × Int) :=
  state.nodes.zipIdx.map fun ((_, value), i) => (Sum.inr i, value)

private def copyList (front : Bool) (dest : Option (CopyList Nat)) (source : CopySource) :
    CopyResult :=
  match dest with
  | none => ⟨true, none, source⟩
  | some dest =>
    let original := oldNodes dest
    match source with
    | .absent => ⟨true, some ⟨true, original⟩, .absent⟩
    | .separate state =>
      let entries := freshNodes state
      let result := if front then copyFront state.nodes.length original entries.reverse
        else copyBack state.nodes.length original entries
      ⟨false, some ⟨true, result⟩, .separate state⟩
    | .self =>
      let entries := freshNodes dest
      -- The loop reads the original length before any insertion. All cursor
      -- positions inside that bound visit original nodes, even on self-copy.
      let result := if front then copyFront dest.nodes.length original entries.reverse
        else copyBack dest.nodes.length original entries
      ⟨false, some ⟨true, result⟩, .self⟩

/-- Go 1.27.0, src/container/list/list.go:221–226. -/
def pushBackList := copyList false

/-- Go 1.27.0, src/container/list/list.go:230–235. -/
def pushFrontList := copyList true

private theorem copyBack_full (dest source : List α) :
    copyBack source.length dest source = dest ++ source := by
  induction source generalizing dest with
  | nil => simp [copyBack]
  | cons entry remaining ih => simp [copyBack, ih, List.append_assoc]

private theorem copyFront_full (dest source : List α) :
    copyFront source.length dest source = source.reverse ++ dest := by
  induction source generalizing dest with
  | nil => simp [copyFront]
  | cons entry remaining ih => simp [copyFront, ih, List.append_assoc]

private theorem freshNodes_length (state : CopyList Nat) :
    (freshNodes state).length = state.nodes.length := by
  simp [freshNodes]

/-- Every copied identity is fresh, and its ordinal occurs exactly once. -/
theorem copy_freshIdentities (state : CopyList Nat) :
    (freshNodes state).map Prod.fst = (List.range state.nodes.length).map Sum.inr := by
  calc
    _ = (state.nodes.zipIdx.map Prod.snd).map Sum.inr := by simp only [freshNodes, List.map_map, Function.comp_def]
    _ = _ := by rw [List.zipIdx_map_snd, List.range_eq_range']

theorem copy_freshPayloads (state : CopyList Nat) :
    (freshNodes state).map Prod.snd = state.nodes.map Prod.snd := by
  calc
    _ = (state.nodes.zipIdx.map Prod.fst).map Prod.snd := by
      simp only [freshNodes, List.map_map, Function.comp_def]
    _ = _ := by rw [List.zipIdx_map_fst]

theorem pushBackList_separate (dest source : CopyList Nat) :
    pushBackList (some dest) (.separate source) =
      ⟨false, some ⟨true, oldNodes dest ++ freshNodes source⟩, .separate source⟩ := by
  rw [pushBackList, copyList, ← freshNodes_length source, copyBack_full]
  rfl

theorem pushFrontList_separate (dest source : CopyList Nat) :
    pushFrontList (some dest) (.separate source) =
      ⟨false, some ⟨true, freshNodes source ++ oldNodes dest⟩, .separate source⟩ := by
  have length : (freshNodes source).reverse.length = source.nodes.length := by
    simp [freshNodes_length]
  rw [pushFrontList, copyList, ← length, copyFront_full, List.reverse_reverse]
  rfl

theorem pushBackList_self (dest : CopyList Nat) :
    pushBackList (some dest) .self =
      ⟨false, some ⟨true, oldNodes dest ++ freshNodes dest⟩, .self⟩ := by
  rw [pushBackList, copyList, ← freshNodes_length dest, copyBack_full]
  rfl

theorem pushFrontList_self (dest : CopyList Nat) :
    pushFrontList (some dest) .self =
      ⟨false, some ⟨true, freshNodes dest ++ oldNodes dest⟩, .self⟩ := by
  have length : (freshNodes dest).reverse.length = dest.nodes.length := by
    simp [freshNodes_length]
  rw [pushFrontList, copyList, ← length, copyFront_full, List.reverse_reverse]
  rfl

theorem pushBackList_nilSource (dest : CopyList Nat) :
    pushBackList (some dest) .absent = ⟨true, some ⟨true, oldNodes dest⟩, .absent⟩ := rfl

theorem pushFrontList_nilSource (dest : CopyList Nat) :
    pushFrontList (some dest) .absent = ⟨true, some ⟨true, oldNodes dest⟩, .absent⟩ := rfl

theorem pushBackList_nilReceiver (source : CopySource) :
    pushBackList none source = ⟨true, none, source⟩ := rfl

theorem pushFrontList_nilReceiver (source : CopySource) :
    pushFrontList none source = ⟨true, none, source⟩ := rfl

end GoLean.Container.LinkedList
