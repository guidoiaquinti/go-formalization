import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

private def feedbackBlocks (encrypt : List (BitVec 8) → List (BitVec 8)) :
    Nat → List (BitVec 8) → List (BitVec 8) × List (BitVec 8)
  | 0, feedback => ([], feedback)
  | n + 1, feedback =>
    let next := encrypt feedback
    let (tail, final) := feedbackBlocks encrypt n next
    (next ++ tail, final)

/-- Go 1.27.0 crypto/cipher/ofb.go:55–70. The feedback length is the
positive block size; encryption returns a block of the same size. -/
def ofbRefill (encrypt : List (BitVec 8) → List (BitVec 8))
    (capacity used : Nat) (output feedback : List (BitVec 8)) :
    List (BitVec 8) × List (BitVec 8) × Nat :=
  let unread := output.drop used
  if used < unread.length then (output, feedback, used)
  else
    let count := (capacity - unread.length - 1) / feedback.length
    let (fresh, final) := feedbackBlocks encrypt count feedback
    (unread ++ fresh, final, 0)

theorem ofbRefill_skip (encrypt : List (BitVec 8) → List (BitVec 8))
    (capacity used : Nat) (output feedback : List (BitVec 8))
    (h : used < (output.drop used).length) :
    ofbRefill encrypt capacity used output feedback = (output, feedback, used) := by
  simp only [ofbRefill, ite_eq_left h]

end GoLean.Crypto.Cipher
