import Init.Data.List.Lex
import Init.Data.List.Sort.Lemmas
import GoLean.Go.Doc.NameParts
import GoLean.Unicode.Classification
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Go.Doc

structure SortedFuncEntry where
  identity : Nat
  name : List Nat
  origin : List UInt8
  level : Int
  hasDecl : Bool

private def exportedOrigin (origin : List UInt8) : Bool :=
  let (rune, _) := GoLean.Unicode.Utf8.decodeRuneInString ((removeStar origin).map UInt8.toNat)
  GoLean.Unicode.Classification.isUpper (Int.ofNat rune)

private def includeFunc (allMethods : Bool) (entry : SortedFuncEntry) : Bool :=
  entry.hasDecl && (allMethods || entry.level == 0 || !exportedOrigin entry.origin)

private def collectFuncs (allMethods : Bool) :
    List (Option SortedFuncEntry) → Except Unit (List SortedFuncEntry)
  | [] => .ok []
  | none :: _ => .error ()
  | some entry :: rest => do
    let tail ← collectFuncs allMethods rest
    return if includeFunc allMethods entry then entry :: tail else tail

private def nameLE (a b : SortedFuncEntry) : Bool := decide (a.name ≤ b.name)

/-- Go 1.27.0, src/go/doc/reader.go:893–913. Input order is an arbitrary
map enumeration. Sorting is projected to a sorted permutation; Go does not
specify the relative order of equal names. The capacity is the map size. -/
def sortedFuncs (entries : List (Option SortedFuncEntry)) (allMethods : Bool) :
    Except Unit (Nat × List SortedFuncEntry) := do
  let retained ← collectFuncs allMethods entries
  return (entries.length, retained.mergeSort nameLE)

private theorem sortByName (entries : List SortedFuncEntry) :
    (entries.mergeSort nameLE).Pairwise (fun a b => a.name ≤ b.name) := by
  have sorted := List.pairwise_mergeSort (le := nameLE)
    (fun a b c ab bc => by
      exact decide_eq_true (List.le_trans (of_decide_eq_true ab) (of_decide_eq_true bc)))
    (fun a b => by
      rcases List.le_total a.name b.name with ab | ba
      · simp [nameLE, ab]
      · simp [nameLE, ba])
    entries
  simpa [nameLE] using sorted

private theorem collectFuncs_spec (entries : List (Option SortedFuncEntry)) (allMethods : Bool) :
    collectFuncs allMethods entries =
      if entries.all Option.isSome then
        .ok ((entries.filterMap id).filter (includeFunc allMethods)) else .error () := by
  induction entries with
  | nil => rfl
  | cons head rest ih =>
    cases head with
    | none => rfl
    | some entry =>
      cases complete : rest.all Option.isSome <;>
        cases selected : includeFunc allMethods entry <;>
        simp [collectFuncs, ih, complete, selected] <;> rfl

theorem sortedFuncs_nilEntry (entries : List (Option SortedFuncEntry)) (allMethods : Bool)
    (present : none ∈ entries) : sortedFuncs entries allMethods = .error () := by
  have incomplete : entries.all Option.isSome = false := by
    apply Bool.eq_false_iff.mpr
    intro complete
    have := List.all_eq_true.mp complete none present
    contradiction
  simp [sortedFuncs, collectFuncs_spec, incomplete]
  rfl

theorem sortedFuncs_spec (entries : List SortedFuncEntry) (allMethods : Bool) :
    ∃ output, sortedFuncs (entries.map some) allMethods = .ok (entries.length, output) ∧
      output.Perm (entries.filter (fun entry => entry.hasDecl &&
        (allMethods || entry.level == 0 || !exportedOrigin entry.origin))) ∧
      output.Pairwise (fun a b => a.name ≤ b.name) := by
  have collected : collectFuncs allMethods (entries.map some) =
      .ok (entries.filter (includeFunc allMethods)) := by
    simp [collectFuncs_spec, List.filterMap_map, Function.comp_def]
  refine ⟨_, ?_, List.mergeSort_perm _ _, sortByName _⟩
  simp [sortedFuncs, collected]
  rfl

end GoLean.Go.Doc
