import GoLean.Crypto.Md5.BlockGeneric

namespace GoLean.Crypto.Md5

/-- Go 1.27.0 crypto/md5/md5block_decl.go:12, md5block_arm64.s:11–169 and
md5block_generic.go:11–13. The ARM64 entry clears the six low length bits
and dispatches the complete prefix. Its compression is represented by the
portable round schedule rather than by individual ARM64 instructions. -/
def md5Block (state : ChainingWords) (input : List (BitVec 8)) : ChainingWords :=
  let full := input.length / 64 * 64
  if full = 0 then state else blockGeneric state (input.take full)

theorem md5Block_short (state : ChainingWords) (input : List (BitVec 8))
    (short : input.length < 64) : md5Block state input = state := by
  simp [md5Block, Nat.div_eq_of_lt short]

theorem md5Block_aligned (state : ChainingWords) (input : List (BitVec 8))
    (aligned : input.length % 64 = 0) : md5Block state input = blockGeneric state input := by
  have full : input.length / 64 * 64 = input.length := by omega
  by_cases empty : input.length = 0
  · have short : input.length < 64 := by omega
    rw [md5Block_short state input short, blockGeneric_short state input short]
  · simp [md5Block, full, empty]

end GoLean.Crypto.Md5
