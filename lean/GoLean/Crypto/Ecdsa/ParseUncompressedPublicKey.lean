import GoLean.Crypto.Ecdsa.PrivateKeyBytes

namespace GoLean.Crypto.Ecdsa

private def decodeCoordinate (bytes : List Nat) : Nat :=
  bytes.foldl (fun value byte => value * 256 + byte) 0

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:107–131 and 640–648.
FIPS point validation after the length check is represented by onCurve. -/
def parseUncompressedPublicKey (curve : ScalarCurve) (raw : List Nat) (onCurve : Bool) :
    Except String (Nat × Nat) :=
  if raw.head? != some 4 then .error "prefix"
  else if curve.bits = 0 then .error "unsupported"
  else
    let width := (curve.bits + 7) / 8
    if raw.length ≠ 1 + 2 * width then .error "length"
    else if !onCurve then .error "point"
    else .ok (decodeCoordinate (raw.tail.take width), decodeCoordinate (raw.tail.drop width))

theorem parseUncompressedPublicKey_prefix (curve : ScalarCurve) (raw : List Nat)
    (onCurve : Bool) (bad : raw.head? ≠ some 4) :
    parseUncompressedPublicKey curve raw onCurve = .error "prefix" := by
  simp [parseUncompressedPublicKey, bad]

theorem parseUncompressedPublicKey_fields (curve : ScalarCurve) (x y : List Nat)
    (supported : curve.bits ≠ 0) (hx : x.length = (curve.bits + 7) / 8)
    (hy : y.length = (curve.bits + 7) / 8) :
    parseUncompressedPublicKey curve (4 :: (x ++ y)) true =
      .ok (decodeCoordinate x, decodeCoordinate y) := by
  have size : (4 :: (x ++ y)).length = 1 + 2 * ((curve.bits + 7) / 8) := by
    simp only [List.length_cons, List.length_append]
    omega
  simp only [parseUncompressedPublicKey, List.head?_cons, bne_self_eq_false, Bool.false_eq_true,
    ite_false, supported, size, ne_self_iff_false, Bool.not_true, List.tail_cons]
  rw [← hx]
  simp

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:125–131, 570–576 and 640–648.
Unlike the public wrapper, the helper permits a compressed point that FIPS
validation accepts. FIPS retains the original byte encoding, so the affine
split reads the whole payload as X and an empty slice as Y. -/
def parseUncompressedPublicKeyHelper (curve : ScalarCurve) (raw : List Nat)
    (accepted : Bool) : Except String (Nat × Nat) :=
  if raw.head? = none ∨ raw.head? = some 0 then .error "encoding"
  else if raw.head? = some 4 then parseUncompressedPublicKey curve raw accepted
  else
    let width := (curve.bits + 7) / 8
    if (raw.head? = some 2 ∨ raw.head? = some 3) ∧ raw.length = 1 + width then
      if accepted then .ok (decodeCoordinate (raw.tail.take width), decodeCoordinate (raw.tail.drop width))
      else .error "point"
    else .error "length"

theorem parseUncompressedPublicKeyHelper_uncompressed (curve : ScalarCurve)
    (payload : List Nat) (accepted : Bool) :
    parseUncompressedPublicKeyHelper curve (4 :: payload) accepted =
      parseUncompressedPublicKey curve (4 :: payload) accepted := by
  simp [parseUncompressedPublicKeyHelper]

theorem parseUncompressedPublicKeyHelper_compressed (curve : ScalarCurve)
    (tag : Nat) (payload : List Nat) (tagOK : tag = 2 ∨ tag = 3)
    (size : payload.length = (curve.bits + 7) / 8) :
    parseUncompressedPublicKeyHelper curve (tag :: payload) true =
      .ok (decodeCoordinate payload, 0) := by
  rcases tagOK with rfl | rfl <;>
    simp [parseUncompressedPublicKeyHelper, ← size, decodeCoordinate] <;> omega

end GoLean.Crypto.Ecdsa
