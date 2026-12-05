import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

private def incrementLE : List (BitVec 8) → List (BitVec 8)
  | [] => []
  | b :: rest =>
    let next := b + 1
    next :: (if next == 0 then incrementLE rest else rest)

private def refillBlocks (encrypt : List (BitVec 8) → List (BitVec 8)) :
    Nat → List (BitVec 8) → List (BitVec 8) × List (BitVec 8)
  | 0, ctr => ([], ctr)
  | n + 1, ctr =>
    let (tail, final) := refillBlocks encrypt n (incrementLE ctr.reverse).reverse
    (encrypt ctr ++ tail, final)

/-- Go 1.27.0 crypto/cipher/ctr.go:75–94. Compact the unread suffix,
fill each full block that fits, and reset the read position. The cipher
callback must return exactly one block and leave the counter unchanged. -/
def ctrRefill (encrypt : List (BitVec 8) → List (BitVec 8))
    (capacity used : Nat) (output ctr : List (BitVec 8)) :
    List (BitVec 8) × List (BitVec 8) × Nat :=
  let unread := output.drop used
  let (fresh, final) := refillBlocks encrypt ((capacity - unread.length) / ctr.length) ctr
  (unread ++ fresh, final, 0)

theorem ctrRefill_noRoom (encrypt : List (BitVec 8) → List (BitVec 8))
    (capacity used : Nat) (output ctr : List (BitVec 8))
    (h : (capacity - (output.drop used).length) / ctr.length = 0) :
    ctrRefill encrypt capacity used output ctr = (output.drop used, ctr, 0) := by
  simp only [ctrRefill, h, refillBlocks, List.append_nil]

end GoLean.Crypto.Cipher
