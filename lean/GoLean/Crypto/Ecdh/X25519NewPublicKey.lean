import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Ecdh

/-- Go 1.27.0 crypto/ecdh/x25519.go:69–80 checks FIPS policy first,
then length. The receiver token and bytes represent the constructed key. -/
def x25519NewPublicKey (enforced present : Bool) (key : List (BitVec 8)) :
    Except String (Bool × List (BitVec 8)) :=
  if enforced then .error "crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode"
  else if key.length ≠ 32 then .error "crypto/ecdh: invalid public key"
  else .ok (present, key)

theorem x25519NewPublicKey_enforced (present : Bool) (key : List (BitVec 8)) :
    x25519NewPublicKey true present key =
      .error "crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode" := rfl

theorem x25519NewPublicKey_accepts (present : Bool) (key : List (BitVec 8))
    (valid : key.length = 32) :
    x25519NewPublicKey false present key = .ok (present, key) := by
  simp [x25519NewPublicKey, valid]

def x25519Basepoint : List (BitVec 8) := 9 :: List.replicate 31 0

/-- Go 1.27.0 crypto/ecdh/x25519.go:49–67 checks policy and length
before deriving the public bytes with the fixed X25519 basepoint. -/
def x25519NewPrivateKey (derivePublic : List (BitVec 8) → List (BitVec 8) → List (BitVec 8))
    (enforced present : Bool) (key : List (BitVec 8)) :
    Except String (Bool × List (BitVec 8) × List (BitVec 8)) :=
  if enforced then .error "crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode"
  else if key.length ≠ 32 then .error "crypto/ecdh: invalid private key size"
  else .ok (present, key, derivePublic key x25519Basepoint)

theorem x25519NewPrivateKey_enforced (derivePublic : List (BitVec 8) → List (BitVec 8) → List (BitVec 8))
    (present : Bool) (key : List (BitVec 8)) :
    x25519NewPrivateKey derivePublic true present key =
      .error "crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode" := rfl

theorem x25519NewPrivateKey_derives (derivePublic : List (BitVec 8) → List (BitVec 8) → List (BitVec 8))
    (present : Bool) (key : List (BitVec 8)) (valid : key.length = 32) :
    x25519NewPrivateKey derivePublic false present key =
      .ok (present, key, derivePublic key (9 :: List.replicate 31 0)) := by
  simp [x25519NewPrivateKey, x25519Basepoint, valid]

end GoLean.Crypto.Ecdh
