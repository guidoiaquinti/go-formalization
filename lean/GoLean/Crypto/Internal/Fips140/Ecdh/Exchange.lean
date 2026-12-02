namespace GoLean.Crypto.Internal.Fips140.Ecdh

def curveMismatch := "crypto/ecdh: mismatched curves"
def identityPublicKey := "crypto/ecdh: public key is the identity element"

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:239–270.
The three callbacks represent SetBytes, ScalarMult and BytesX. -/
def exchange (curve localCurve peerCurve localPublicLength : Nat)
    (scalar peer : List (BitVec 8))
    (parse : List (BitVec 8) → Except String α)
    (multiply : α → List (BitVec 8) → Except String α)
    (encodeX : α → Except String (List (BitVec 8))) : Except String (List (BitVec 8)) :=
  if curve != localCurve then .error curveMismatch
  else if localCurve != peerCurve then .error curveMismatch
  else if localPublicLength == 1 then .error identityPublicKey
  else do
    let point ← parse peer
    let product ← multiply point scalar
    encodeX product

theorem exchange_localMismatch (c l r n : Nat) (scalar peer : List (BitVec 8))
    (parse : List (BitVec 8) → Except String α)
    (mul : α → List (BitVec 8) → Except String α)
    (encode : α → Except String (List (BitVec 8))) (different : c ≠ l) :
    exchange c l r n scalar peer parse mul encode = .error curveMismatch := by
  simp [exchange, different]

theorem exchange_identity (c : Nat) (scalar peer : List (BitVec 8))
    (parse : List (BitVec 8) → Except String α)
    (mul : α → List (BitVec 8) → Except String α)
    (encode : α → Except String (List (BitVec 8))) :
    exchange c c c 1 scalar peer parse mul encode = .error identityPublicKey := by
  simp [exchange]

end GoLean.Crypto.Internal.Fips140.Ecdh
