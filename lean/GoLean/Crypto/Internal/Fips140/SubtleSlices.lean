import Init.Data.BitVec.Lemmas

namespace GoLean.Crypto.Internal.Fips140.SubtleSlices

abbrev Byte := BitVec 8

private def difference (acc : Byte) : List Byte → List Byte → Byte
  | x :: xs, y :: ys => difference (acc ||| (x ^^^ y)) xs ys
  | _, _ => acc

/-- Go 1.27.0 crypto/internal/fips140/subtle/constant_time.go:17–29. -/
def constantTimeCompare (x y : List Byte) : Nat :=
  if x.length != y.length then 0
  else if difference 0 x y == 0 then 1 else 0

private def copyLoop (xMask yMask : Byte) : Nat → Nat → Nat → List Byte → List Byte
  | 0, _, _, cells => cells
  | n + 1, x, y, cells =>
    let left := cells[x]?.getD 0
    let right := cells[y]?.getD 0
    let written := (left &&& xMask) ||| (right &&& yMask)
    copyLoop xMask yMask n (x + 1) (y + 1) (cells.set x written)

/-- Go 1.27.0 crypto/internal/fips140/subtle/constant_time.go:65–76.
Both views are projected into one addressable backing list. A mismatch
panics before writing. The selector is restricted to its documented values. -/
def constantTimeCopy (copy : Bool) (cells : List Byte) (x xLength y yLength : Nat) :
    Option (List Byte) :=
  if xLength != yLength then none
  else
    let xMask : Byte := (if copy then 1 else 0) - 1
    some (copyLoop xMask (~~~xMask) xLength x y cells)

private theorem difference_zero (x y : List Byte) (acc : Byte)
    (sameLength : x.length = y.length) :
    difference acc x y = 0 ↔ acc = 0 ∧ x = y := by
  induction x generalizing y acc with
  | nil => cases y <;> simp_all [difference]
  | cons head tail ih =>
    cases y with
    | nil => simp at sameLength
    | cons next rest =>
      have equalTail : tail.length = rest.length := by simpa using sameLength
      change difference (acc ||| (head ^^^ next)) tail rest = (0 : Byte) ↔ _
      rw [ih rest (acc ||| (head ^^^ next)) equalTail]
      simp [BitVec.or_eq_zero_iff, BitVec.xor_eq_zero_iff, and_assoc]

theorem constantTimeCompare_equal (x y : List Byte) :
    constantTimeCompare x y = 1 ↔ x = y := by
  by_cases sameLength : x.length = y.length
  · have noDifference : difference (0 : Byte) x y = 0 ↔ x = y := by
      simpa using difference_zero x y 0 sameLength
    simp [constantTimeCompare, sameLength, beq_iff_eq]
    exact noDifference
  · have different : x ≠ y := fun same => sameLength (congrArg List.length same)
    simp [constantTimeCompare, bne_iff_ne, sameLength, different]

theorem constantTimeCopy_mismatch (selector : Bool) (cells : List Byte) (x n y m : Nat)
    (different : n ≠ m) : constantTimeCopy selector cells x n y m = none := by
  simp [constantTimeCopy, bne_iff_ne, different]

theorem constantTimeCopy_forwardOverlap (tail : List Byte) :
    constantTimeCopy true (0 :: 17 :: 34 :: tail) 1 2 0 2 =
      some (0 :: 0 :: 0 :: tail) := by simp +decide [constantTimeCopy, copyLoop]

end GoLean.Crypto.Internal.Fips140.SubtleSlices

namespace GoLean.Crypto.Subtle

-- Go 1.27.0 crypto/subtle/constant_time.go:21–23 and 44–46.
def constantTimeCompare := GoLean.Crypto.Internal.Fips140.SubtleSlices.constantTimeCompare
def constantTimeCopy := GoLean.Crypto.Internal.Fips140.SubtleSlices.constantTimeCopy

theorem constantTimeCompare_equal (x y : List (BitVec 8)) :
    constantTimeCompare x y = 1 ↔ x = y :=
  GoLean.Crypto.Internal.Fips140.SubtleSlices.constantTimeCompare_equal x y

theorem constantTimeCopy_forwardOverlap (tail : List (BitVec 8)) :
    constantTimeCopy true (0 :: 17 :: 34 :: tail) 1 2 0 2 = some (0 :: 0 :: 0 :: tail) :=
  GoLean.Crypto.Internal.Fips140.SubtleSlices.constantTimeCopy_forwardOverlap tail

end GoLean.Crypto.Subtle
