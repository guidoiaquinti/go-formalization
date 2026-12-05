import Init.Data.List.Sort.Lemmas

namespace GoLean.Go.Types.UnifierString

structure Binding where
  id : Nat
  name : String
  inferred : Option String

private def byID (a b : Binding) : Bool := a.id ≤ b.id

private def entryText (b : Binding) : String :=
  b.name ++ ": " ++ b.inferred.getD "<nil>"

def render (bindings : List Binding) : String :=
  "[" ++ String.intercalate ", " ((bindings.mergeSort byID).map entryText) ++ "]"

def frame (ordered : List Binding) : String :=
  "[" ++ String.intercalate ", " (ordered.map fun b =>
    match b.inferred with
    | none => b.name ++ ": " ++ "<nil>"
    | some ty => b.name ++ ": " ++ ty) ++ "]"

private theorem frame_eq (ordered : List Binding) :
    "[" ++ String.intercalate ", " (ordered.map entryText) ++ "]" = frame ordered := by
  unfold frame
  congr 3
  apply List.map_congr_left
  intro b _
  cases h : b.inferred <;> simp [entryText, h]

theorem ordered_frame (bindings : List Binding) :
    ∃ ordered, ordered.Perm bindings ∧
      ordered.Pairwise (fun a b => a.id ≤ b.id) ∧ render bindings = frame ordered := by
  refine ⟨bindings.mergeSort byID, List.mergeSort_perm _ _, ?_, frame_eq _⟩
  have ht (a b c : Binding) (ab : byID a b) (bc : byID b c) : byID a c := by
    simp [byID] at *
    exact Nat.le_trans ab bc
  have htotal (a b : Binding) : byID a b || byID b a := by
    rcases Nat.le_total a.id b.id with h | h <;> simp [byID, h]
  simpa [byID] using List.pairwise_mergeSort ht htotal bindings

theorem empty : render [] = "[]" := by simp [render]

end GoLean.Go.Types.UnifierString
