import GoLean.Math.Bits.Arithmetic

namespace GoLean.Crypto.Internal.Fips140

private def readChunk (xs : List (BitVec 8)) : BitVec 64 :=
  xs.foldl (fun word byte => (word <<< 8) ||| byte.zeroExtend 64) 0

private def borrowLoop : Nat → Bool → List (BitVec 8) → List (BitVec 8) → Bool
  | 0, borrow, _, _ => borrow
  | fuel + 1, borrow, x, y =>
    if x.length > 8 then
      let split := x.length - 8
      let (left, right) := (readChunk (x.drop split), readChunk (y.drop split))
      let next := (GoLean.Math.Bits.sub64 right left borrow).2
      borrowLoop fuel next (x.take split) (y.take split)
    else if x.isEmpty then borrow
    else (GoLean.Math.Bits.sub64 (readChunk y) (readChunk x) borrow).2

/-- Go 1.27.0 crypto/internal/fips140/subtle/constant_time.go:35–60.
The final short chunk is zero-padded on the left. This padding is implicit
in the zero-initialized big-endian fold. -/
def constantTimeLessOrEqBytes (x y : List (BitVec 8)) : Nat :=
  if x.length != y.length then 0
  else if borrowLoop (x.length + 1) false x y then 0 else 1

private theorem borrow_zero (x y : BitVec 64) :
    (GoLean.Math.Bits.sub64 y x false).2 = decide (y.toNat < x.toNat) := by
  have spec := GoLean.Math.Bits.sub64_spec y x false
  let result := GoLean.Math.Bits.sub64 y x false
  have bound := result.1.isLt
  change result.1.toNat + x.toNat + 0 = y.toNat + (if result.2 then 2^64 else 0) at spec
  change result.2 = _
  cases flag : result.2 with
  | false =>
    have notBorrow : ¬ y.toNat < x.toNat := by simp [flag] at spec; omega
    simp [notBorrow]
  | true =>
    have borrow : y.toNat < x.toNat := by simp [flag] at spec; omega
    simp [borrow]

theorem constantTimeLessOrEqBytes_one (x y : BitVec 8) :
    constantTimeLessOrEqBytes [x] [y] = (if x.toNat ≤ y.toNat then 1 else 0) := by
  change (if (GoLean.Math.Bits.sub64 (readChunk [y]) (readChunk [x]) false).2 then 0 else 1) = _
  rw [borrow_zero]
  have readValue (byte : BitVec 8) : (readChunk [byte]).toNat = byte.toNat := by
    have fits : byte.toNat < 2^64 := by
      have bound := byte.isLt
      omega
    simp [readChunk, BitVec.zeroExtend, BitVec.toNat_setWidth, Nat.mod_eq_of_lt fits]
  rw [readValue, readValue]
  by_cases ordered : x.toNat ≤ y.toNat
  · simp [ordered, Nat.not_lt_of_ge ordered]
  · simp [ordered, Nat.lt_of_not_ge ordered]

end GoLean.Crypto.Internal.Fips140
