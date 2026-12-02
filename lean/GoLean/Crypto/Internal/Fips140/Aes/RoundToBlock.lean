namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/ctr.go:53–61. The result
contains the stored offset and an overflow panic flag. A nil receiver
panics before any write, represented by none. -/
def roundToBlock (offset : Option (BitVec 64)) : Option (BitVec 64 × Bool) :=
  offset.map fun current =>
    let remainder := current.toNat % 16
    if remainder = 0 then (current, false)
    else
      let sum := current.toNat + (16 - remainder)
      (BitVec.ofNat 64 sum, decide (2^64 ≤ sum))

theorem roundToBlock_ceil (offset : BitVec 64) :
    roundToBlock (some offset) =
      let rounded := ((offset.toNat + 15) / 16) * 16
      some (BitVec.ofNat 64 rounded, decide (2^64 ≤ rounded)) := by
  have bound := offset.isLt
  have repr : BitVec.ofNat 64 offset.toNat = offset := by simp
  by_cases aligned : offset.toNat % 16 = 0
  · have rounded : (offset.toNat + 15) / 16 * 16 = offset.toNat := by omega
    simp [roundToBlock, aligned, rounded, repr, Nat.not_le.mpr bound]
  · have rounded :
        (offset.toNat + 15) / 16 * 16 = offset.toNat + (16 - offset.toNat % 16) := by
      omega
    simp [roundToBlock, aligned, rounded]

theorem roundToBlock_nil : roundToBlock none = none := rfl

end GoLean.Crypto.Internal.Fips140.Aes
