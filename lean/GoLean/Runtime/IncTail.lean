import Init.Data.BitVec.Lemmas

namespace GoLean.Runtime.IncTail

inductive Result where
  | returned (word : BitVec 64)
  | fatal (stored : BitVec 64)
  deriving DecidableEq

/-- runtime/mspanset.go:398. The atomic addition happens before the low-half
    overflow check. The fatal observation records the stored word used by the
    runtime diagnostic. -/
def incTail (word : BitVec 64) : Result :=
  let after := word + 1#64
  if after.setWidth 32 == 0#32 then .fatal after else .returned after

theorem incTail_wrap_tail (word : BitVec 64) (h : word.setWidth 32 = 0xffffffff) :
    incTail word = .fatal (word + 1#64) := by
  have low : (word + 1#64).setWidth 32 = 0#32 := by
    rw [BitVec.setWidth_add _ _ (by decide), h]
    decide
  simp [incTail, low]

theorem incTail_returns (word : BitVec 64) (h : (word + 1#64).setWidth 32 ≠ 0#32) :
    incTail word = .returned (word + 1#64) := by
  simp [incTail, h]

end GoLean.Runtime.IncTail
