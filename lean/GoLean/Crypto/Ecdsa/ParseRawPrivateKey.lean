import GoLean.Crypto.Ecdsa.PrivateKeyBytes

namespace GoLean.Crypto.Ecdsa

private def decodeScalar (raw : List Nat) : Nat :=
  raw.foldl (fun value byte => value * 256 + byte) 0

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:246–272, 577–581 and
crypto/internal/fips140/ecdsa/ecdsa.go:163–180. The affine pair summarizes
the generator multiplication and point encoding for an accepted scalar. -/
def parseRawPrivateKey (curve : ScalarCurve) (raw : List Nat) (affine : Nat × Nat) :
    Option (Nat × Nat × Nat) :=
  if curve.bits = 0 then none
  else if raw.length ≠ (curve.bits + 7) / 8 then none
  else
    let d := decodeScalar raw
    if d = 0 ∨ d ≥ curve.order then none
    else some (d, affine.1, affine.2)

theorem parseRawPrivateKey_unsupported (raw : List Nat) (affine : Nat × Nat) :
    parseRawPrivateKey .unsupported raw affine = none := rfl

theorem parseRawPrivateKey_length (curve : ScalarCurve) (raw : List Nat) (affine : Nat × Nat)
    (wrong : raw.length ≠ (curve.bits + 7) / 8) :
    parseRawPrivateKey curve raw affine = none := by
  by_cases unsupported : curve.bits = 0 <;> simp [parseRawPrivateKey, unsupported, wrong]

theorem parseRawPrivateKey_valid (curve : ScalarCurve) (raw : List Nat) (affine : Nat × Nat)
    (supported : curve.bits ≠ 0) (width : raw.length = (curve.bits + 7) / 8)
    (positive : decodeScalar raw ≠ 0) (bounded : decodeScalar raw < curve.order) :
    parseRawPrivateKey curve raw affine = some (decodeScalar raw, affine.1, affine.2) := by
  simp [parseRawPrivateKey, supported, width, positive, Nat.not_le.mpr bounded]

end GoLean.Crypto.Ecdsa
