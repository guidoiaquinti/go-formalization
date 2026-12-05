import GoLean.Crypto.Ecdsa.AddASN1IntBytes

namespace GoLean.Crypto.Ecdsa

private def magnitudeBytes (n : Nat) : List (BitVec 8) :=
  let width := (n.log2 + 8) / 8
  (List.range width).map fun i => BitVec.ofNat 8 (n >>> (8 * (width - 1 - i)))

/-- Go 1.27.0 crypto/ecdsa/ecdsa_legacy.go:149–158. The callback
represents VerifyASN1 for the chosen public key and digest. -/
def verify (r s : Int) (verifyASN1 : List (BitVec 8) → Bool) : Bool :=
  if r ≤ 0 ∨ s ≤ 0 then false
  else
    match encodeSignature (magnitudeBytes r.toNat) (magnitudeBytes s.toNat) with
    | .error _ => false
    | .ok encoded => verifyASN1 encoded

theorem verify_nonpositive (r s : Int) (verifyASN1 : List (BitVec 8) → Bool)
    (rejected : r ≤ 0 ∨ s ≤ 0) : verify r s verifyASN1 = false := by
  simp [verify, rejected]

theorem verify_delegates (r s : Int) (verifyASN1 : List (BitVec 8) → Bool)
    (rPositive : 0 < r) (sPositive : 0 < s) (encoded : List (BitVec 8))
    (packed : encodeSignature (magnitudeBytes r.toNat) (magnitudeBytes s.toNat) = .ok encoded) :
    verify r s verifyASN1 = verifyASN1 encoded := by
  simp [verify, Int.not_le.mpr rPositive, Int.not_le.mpr sPositive, packed]

end GoLean.Crypto.Ecdsa
