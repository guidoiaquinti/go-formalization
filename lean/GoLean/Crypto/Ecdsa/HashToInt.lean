import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Ecdsa

/-- Go 1.27.0 crypto/ecdsa/ecdsa_legacy.go:42–54. The order width
is the bit length of the curve order. Trim whole bytes before shifting. -/
def hashToInt (orderBits : Nat) (hash : List (BitVec 8)) : Nat :=
  let trimmed := hash.take ((orderBits + 7) / 8)
  let value := trimmed.foldl (fun acc b => acc * 256 + b.toNat) 0
  value >>> (trimmed.length * 8 - orderBits)

theorem hashToInt_short (bits : Nat) (hash : List (BitVec 8))
    (fits : hash.length * 8 ≤ bits) :
    hashToInt bits hash = hash.foldl (fun acc b => acc * 256 + b.toNat) 0 := by
  have bound : hash.length ≤ (bits + 7) / 8 := by omega
  simp [hashToInt, List.take_of_length_le bound, Nat.sub_eq_zero_of_le fits]

end GoLean.Crypto.Ecdsa
