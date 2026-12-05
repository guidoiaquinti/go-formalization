import GoLean.Crypto.Ecdsa.PublicKeyEqual

namespace GoLean.Crypto.Ecdsa

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:218–224. With nonnil receiver
and peer, compare public keys before inspecting either private scalar.
A missing peer represents an argument of a different dynamic type. -/
def privateKeyEqual (pub : PublicKeyView) (scalar : Option Int)
    (other : Option (PublicKeyView × Option Int)) : Except Unit Bool :=
  match other with
  | none => .ok false
  | some (peer, peerScalar) =>
    if publicKeyEqual pub (some peer) then bigIntEqual scalar peerScalar else .ok false

theorem privateKeyEqual_shortCircuit (a b : PublicKeyView) (d e : Option Int)
    (different : publicKeyEqual a (some b) = false) :
    privateKeyEqual a d (some (b, e)) = .ok false := by
  simp [privateKeyEqual, different]

theorem privateKeyEqual_matching (a b : PublicKeyView) (d e : Int)
    (matching : publicKeyEqual a (some b) = true) :
    privateKeyEqual a (some d) (some (b, some e)) = .ok true ↔ d.natAbs = e.natAbs := by
  simpa [privateKeyEqual, matching] using bigIntEqual_iff d e

end GoLean.Crypto.Ecdsa
