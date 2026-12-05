import GoLean.Go.Doc.Comment.ListSpacing
import Init.Data.UInt.Lemmas

namespace GoLean.Go.Doc.Comment

inductive BlockSpacing where
  | other
  | list (before between : Bool) (items : Option (List (Option Nat)))

/-- Go 1.27.0, src/go/doc/comment/print.go:193–198. Only the list dynamic
type dispatches, including a typed-nil list. -/
def blankBefore : BlockSpacing → Option Bool
  | .other => some true
  | .list before between items => listBlankBefore before between items

theorem blankBefore_other : blankBefore .other = some true := rfl

theorem blankBefore_nilList (before between : Bool) :
    blankBefore (.list before between none) = none := rfl

theorem blankBefore_list (before between : Bool) (items : List (Option Nat)) :
    blankBefore (.list before between (some items)) =
      listBlankBefore before between (some items) := rfl

private def carryInc : List UInt8 → List UInt8
  | [] => [49]
  | byte :: rest =>
    if byte < 57 then (byte + 1) :: rest else 48 :: carryInc rest

/-- Go 1.27.0, src/go/doc/comment/html.go:96–106. Scan from the right.
The test is a raw comparison with ASCII 9. -/
def inc (bytes : List UInt8) : List UInt8 := (carryInc bytes.reverse).reverse

private theorem carryInc_prefix (suffix rest : List UInt8)
    (carry : ∀ b ∈ suffix, 57 ≤ b) :
    carryInc (suffix ++ rest) = List.replicate suffix.length 48 ++ carryInc rest := by
  induction suffix with
  | nil => rfl
  | cons byte tail ih =>
    have large : ¬ byte < 57 := UInt8.not_lt.mpr (carry byte (by simp))
    have later : ∀ b ∈ tail, 57 ≤ b := fun b inTail => carry b (by simp [inTail])
    simp [carryInc, large, ih later, List.replicate_succ]

theorem inc_withStop (leading suffix : List UInt8) (byte : UInt8)
    (stop : byte < 57) (carry : ∀ b ∈ suffix, 57 ≤ b) :
    inc (leading ++ byte :: suffix) = leading ++ (byte + 1) :: List.replicate suffix.length 48 := by
  have reverseCarry : ∀ b ∈ suffix.reverse, 57 ≤ b := fun b mem => carry b (by simpa using mem)
  simp only [inc, List.reverse_append, List.reverse_cons]
  simp only [List.append_assoc, List.singleton_append]
  rw [carryInc_prefix suffix.reverse (byte :: leading.reverse) reverseCarry]
  simp [carryInc, stop, List.reverse_append, List.reverse_replicate, List.reverse_cons,
    List.append_assoc]

theorem inc_allCarry (bytes : List UInt8) (carry : ∀ b ∈ bytes, 57 ≤ b) :
    inc bytes = 49 :: List.replicate bytes.length 48 := by
  have reverseCarry : ∀ b ∈ bytes.reverse, 57 ≤ b := fun b mem => carry b (by simpa using mem)
  have step := carryInc_prefix bytes.reverse [] reverseCarry
  simp only [List.append_nil, carryInc] at step
  simp [inc, step, List.reverse_append, List.reverse_replicate]

end GoLean.Go.Doc.Comment
