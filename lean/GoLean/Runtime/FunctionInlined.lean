import Init.Data.BitVec.Lemmas

namespace GoLean.Runtime.FunctionInlined

/-- Classifies the `entryOff` field of a non-nil runtime function descriptor. -/
def isInlined (entryOffset : BitVec 32) : Bool :=
  entryOffset == BitVec.ofNat 32 4294967295

theorem isInlined_iff (entryOffset : BitVec 32) :
    isInlined entryOffset = true ↔ entryOffset.toNat = 2 ^ 32 - 1 := by
  simp [isInlined, ← BitVec.toNat_inj]

end GoLean.Runtime.FunctionInlined
