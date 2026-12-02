import GoLean.Crypto.Ecdh.IsZero

namespace GoLean.Crypto.Ecdh

inductive X25519Exchange where
  | nilKey
  | lowOrder
  | shared (secret : List (BitVec 8))

/-- Go 1.27.0 crypto/ecdh/x25519.go:82–89. The multiplication
function stands for the result written to the 32-byte output buffer. -/
def x25519ECDH (multiply : List (BitVec 8) → List (BitVec 8) → List (BitVec 8))
    (localKey remoteKey : Option (List (BitVec 8))) : X25519Exchange :=
  match localKey, remoteKey with
  | some scalar, some point =>
    let secret := multiply scalar point
    if isZero secret then .lowOrder else .shared secret
  | _, _ => .nilKey

theorem x25519ECDH_rejectsZero
    (multiply : List (BitVec 8) → List (BitVec 8) → List (BitVec 8))
    (scalar point : List (BitVec 8)) (zero : ∀ b ∈ multiply scalar point, b = 0#8) :
    x25519ECDH multiply (some scalar) (some point) = .lowOrder := by
  simp [x25519ECDH, (isZero_iff _).mpr zero]

theorem x25519ECDH_returnsNonzero
    (multiply : List (BitVec 8) → List (BitVec 8) → List (BitVec 8))
    (scalar point : List (BitVec 8)) (nonzero : isZero (multiply scalar point) = false) :
    x25519ECDH multiply (some scalar) (some point) = .shared (multiply scalar point) := by
  simp [x25519ECDH, nonzero]

end GoLean.Crypto.Ecdh
