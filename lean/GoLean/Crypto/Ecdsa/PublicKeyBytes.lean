import GoLean.Crypto.Ecdsa.PrivateKeyBytes

namespace GoLean.Crypto.Ecdsa

private def coordinateBytes (width value : Nat) : List Nat :=
  (List.range width).map fun i => (value >>> (8 * (width - 1 - i))) % 256

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:144–163, 580–586, 621–637.
The FIPS point validation is represented by onCurve. -/
def publicKeyBytes (curve : ScalarCurve) (x y : Int) (onCurve : Bool) :
    Except String (List Nat) :=
  let bits := curve.bits
  if bits = 0 then .error "unsupported"
  else if x < 0 ∨ y < 0 then .error "negative coordinate"
  else if x.toNat ≥ 2^bits ∨ y.toNat ≥ 2^bits then .error "overflowing coordinate"
  else if !onCurve then .error "invalid point"
  else
    let width := (bits + 7) / 8
    .ok (4 :: (coordinateBytes width x.toNat ++ coordinateBytes width y.toNat))

theorem publicKeyBytes_unsupported (x y : Int) (onCurve : Bool) :
    publicKeyBytes .unsupported x y onCurve = .error "unsupported" := rfl

theorem publicKeyBytes_valid (curve : ScalarCurve) (x y : Int)
    (supported : curve.bits ≠ 0) (hx : 0 ≤ x) (hy : 0 ≤ y)
    (xFits : x.toNat < 2^curve.bits) (yFits : y.toNat < 2^curve.bits) :
    publicKeyBytes curve x y true =
      .ok (4 :: (coordinateBytes ((curve.bits + 7) / 8) x.toNat ++
        coordinateBytes ((curve.bits + 7) / 8) y.toNat)) := by
  simp [publicKeyBytes, supported, Int.not_lt.mpr hx, Int.not_lt.mpr hy,
    Nat.not_le.mpr xFits, Nat.not_le.mpr yFits]

theorem publicKeyBytes_length (curve : ScalarCurve) (x y : Int)
    (supported : curve.bits ≠ 0) (hx : 0 ≤ x) (hy : 0 ≤ y)
    (xFits : x.toNat < 2^curve.bits) (yFits : y.toNat < 2^curve.bits)
    (bytes : List Nat) (encoded : publicKeyBytes curve x y true = .ok bytes) :
    bytes.length = 1 + 2 * ((curve.bits + 7) / 8) := by
  rw [publicKeyBytes_valid curve x y supported hx hy xFits yFits] at encoded
  cases encoded
  simp [coordinateBytes]
  omega

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:621–637. The curve supplies bitSize;
curve membership is checked by the caller after this helper returns. -/
def pointFromAffine (bitSize : Nat) (x y : Int) : Except String (List Nat) :=
  if x < 0 ∨ y < 0 then .error "negative coordinate"
  else if x.toNat ≥ 2^bitSize ∨ y.toNat ≥ 2^bitSize then .error "overflowing coordinate"
  else
    let width := (bitSize + 7) / 8
    .ok (4 :: (coordinateBytes width x.toNat ++ coordinateBytes width y.toNat))

theorem pointFromAffine_negative (bitSize : Nat) (x y : Int)
    (negative : x < 0 ∨ y < 0) :
    pointFromAffine bitSize x y = .error "negative coordinate" := by
  simp [pointFromAffine, negative]

theorem pointFromAffine_fields (bitSize : Nat) (x y : Int)
    (hx : 0 ≤ x) (hy : 0 ≤ y) (xFits : x.toNat < 2^bitSize) (yFits : y.toNat < 2^bitSize) :
    pointFromAffine bitSize x y =
      .ok (4 :: (coordinateBytes ((bitSize + 7) / 8) x.toNat ++
        coordinateBytes ((bitSize + 7) / 8) y.toNat)) := by
  simp [pointFromAffine, Int.not_lt.mpr hx, Int.not_lt.mpr hy,
    Nat.not_le.mpr xFits, Nat.not_le.mpr yFits]

end GoLean.Crypto.Ecdsa
