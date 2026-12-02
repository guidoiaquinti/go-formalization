import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

structure AppendSlices where
  head : List (BitVec 8)
  tail : List (BitVec 8)
  reused : Bool

/-- Go 1.27.0 crypto/cipher/gcm.go:364–373. The backing list spans the
input capacity. A negative append length causes a bounds panic. The
model assumes that the signed length addition does not overflow. -/
def sliceForAppend (backing : List (BitVec 8)) (length : Nat) (extra : Int) :
    Option AppendSlices :=
  if extra < 0 then none
  else
    let total := length + extra.toNat
    let reused := total ≤ backing.length
    let head := if reused then backing.take total
      else backing.take length ++ List.replicate extra.toNat 0
    some ⟨head, head.drop length, reused⟩

theorem sliceForAppend_negative (backing : List (BitVec 8)) (length : Nat) (extra : Int)
    (negative : extra < 0) : sliceForAppend backing length extra = none := by
  simp [sliceForAppend, negative]

theorem sliceForAppend_allocates (backing : List (BitVec 8)) (length extra : Nat)
    (short : backing.length < length + extra) :
    sliceForAppend backing length extra =
      some ⟨backing.take length ++ List.replicate extra 0,
        (backing.take length ++ List.replicate extra 0).drop length, false⟩ := by
  simp [sliceForAppend, Nat.not_le.mpr short]

end GoLean.Crypto.Cipher
