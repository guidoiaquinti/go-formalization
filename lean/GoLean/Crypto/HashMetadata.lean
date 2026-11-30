namespace GoLean.Crypto

/-- Go 1.27.0 crypto/crypto.go:16–21. -/
def hashFunc (hash : BitVec width) : BitVec width := hash

private def digestSizes : List Nat :=
  [0, 16, 16, 20, 28, 32, 48, 64, 36, 20, 28, 32, 48, 64, 28, 32, 32, 32, 48, 64, 64]

/-- Go 1.27.0 crypto/crypto.go:70–132. None represents the explicit panic. -/
def hashSize (hash : BitVec width) : Option Nat :=
  let index := hash.toNat
  if 0 < index ∧ index < 21 then digestSizes[index]? else none

theorem hashFunc_identity (hash : BitVec width) : hashFunc hash = hash := rfl

theorem hashSize_unknown (hash : BitVec width) :
    hashSize hash = none ↔ hash.toNat = 0 ∨ 21 ≤ hash.toNat := by
  unfold hashSize
  dsimp
  split
  · rename_i valid
    have within : hash.toNat < digestSizes.length := valid.2
    rw [List.getElem?_eq_getElem within]
    simp only [Option.some_ne_none, false_iff]
    omega
  · rename_i invalid
    simp only [true_iff]
    omega

theorem hashSize_mldsaMu : hashSize (20 : BitVec 64) = some 64 := rfl

end GoLean.Crypto
