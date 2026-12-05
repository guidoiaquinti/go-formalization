import Init.Data.BitVec.Lemmas
import Init.Data.List.Nat.Range

namespace GoLean.Go.Doc.Comment

/-- Go 1.27.0 src/go/doc/comment/parse.go:548–555.
The advancing byte cursor is represented by simultaneous traversal. -/
def commonPrefix : List (BitVec 8) → List (BitVec 8) → List (BitVec 8)
  | left :: leftTail, right :: rightTail =>
    if left == right then left :: commonPrefix leftTail rightTail else []
  | _, _ => []

/-- Go 1.27.0 src/go/doc/comment/parse.go:1185–1198.
Each live shift tests one half of the source's 128-bit bitmap.
The subtraction in the high-half shift uses Go's byte width. -/
def isIdentASCII (c : BitVec 8) : Bool :=
  let mask : BitVec 128 :=
    (((1 <<< 26) - 1) <<< 65) |||
    (((1 <<< 26) - 1) <<< 97) |||
    (((1 <<< 10) - 1) <<< 48) |||
    (1 <<< 95)
  (((1 : BitVec 64) <<< c) &&& mask.extractLsb' 0 64) |||
    (((1 : BitVec 64) <<< (c - 64)) &&& mask.extractLsb' 64 64) != 0

theorem commonPrefix_spec (left right : List (BitVec 8)) :
    commonPrefix left right =
      ((left.zip right).takeWhile (fun pair => pair.1 == pair.2)).map Prod.fst := by
  induction left generalizing right with
  | nil => simp [commonPrefix]
  | cons a rest ih =>
    cases right with
    | nil => simp [commonPrefix]
    | cons b tail =>
      by_cases equal : a = b
      · simp [commonPrefix, equal, ih]
      · simp [commonPrefix, equal]

private def identRange (c : BitVec 8) : Prop :=
  (48 ≤ c ∧ c ≤ 57) ∨ (65 ≤ c ∧ c ≤ 90) ∨ c = 95 ∨ (97 ≤ c ∧ c ≤ 122)

private instance (c : BitVec 8) : Decidable (identRange c) := by
  unfold identRange
  infer_instance

private theorem identBitmap_exhaustive :
    (List.range 256).all (fun n =>
      decide (isIdentASCII (BitVec.ofNat 8 n) = true ↔ identRange (BitVec.ofNat 8 n))) =
      true := by
  decide +kernel

theorem isIdentASCII_spec (c : BitVec 8) :
    isIdentASCII c = true ↔
      (48 ≤ c ∧ c ≤ 57) ∨ (65 ≤ c ∧ c ≤ 90) ∨ c = 95 ∨ (97 ≤ c ∧ c ≤ 122) := by
  have membership : c.toNat ∈ List.range 256 := List.mem_range.mpr c.isLt
  have proven := of_decide_eq_true (List.all_eq_true.mp identBitmap_exhaustive _ membership)
  have same : BitVec.ofNat 8 c.toNat = c := by
    apply BitVec.eq_of_toNat_eq
    exact Nat.mod_eq_of_lt c.isLt
  simpa only [same, identRange] using proven

end GoLean.Go.Doc.Comment
