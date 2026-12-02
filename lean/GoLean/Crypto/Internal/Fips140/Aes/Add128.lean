import GoLean.Math.Bits.Arithmetic

namespace GoLean.Crypto.Internal.Fips140.Aes

open GoLean.Math.Bits (add64 IsSum)

/-- Go 1.27.0 crypto/internal/fips140/aes/ctr.go:144–148. Add a low
word to a two-word counter, propagating the carry and discarding overflow. -/
def add128 (lo hi x : BitVec 64) : BitVec 64 × BitVec 64 :=
  let (newLo, carry) := add64 lo x false
  let (newHi, _) := add64 hi 0 carry
  (newLo, newHi)

theorem add128_mod (lo hi x : BitVec 64) :
    let (newLo, newHi) := add128 lo hi x
    newLo.toNat + 2^64 * newHi.toNat =
      (lo.toNat + 2^64 * hi.toNat + x.toNat) % 2^128 := by
  let low := add64 lo x false
  let high := add64 hi 0 low.2
  have hLow : low.1.toNat + (if low.2 then 2^64 else 0) = lo.toNat + x.toNat := by
    simpa [low, IsSum] using GoLean.Math.Bits.add64_spec lo x false
  have hHigh : high.1.toNat + (if high.2 then 2^64 else 0) = hi.toNat + low.2.toNat := by
    simpa [high, IsSum] using GoLean.Math.Bits.add64_spec hi 0 low.2
  have loBound := low.1.isLt
  have hiBound := high.1.isLt
  change low.1.toNat + 2^64 * high.1.toNat = _
  cases lc : low.2 <;> cases hc : high.2 <;>
    simp [lc, hc] at hLow hHigh <;> omega

end GoLean.Crypto.Internal.Fips140.Aes
