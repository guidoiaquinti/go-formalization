import GoLean.Crypto.Ecdh.IsZero
import GoLean.Crypto.Internal.Fips140.Ecdh.IsLess

namespace GoLean.Crypto.Internal.Fips140.Ecdh

inductive PrivateKeyOutcome where
  | invalid
  | panic (message : String)
  | key (curve : Nat) (scalar point : List (BitVec 8))

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:189–214. The
callback supplies scalar base multiplication and point encoding. -/
def newPrivateKey (curve : Nat) (order : List (BitVec 8))
    (baseMult : List (BitVec 8) → Except Unit (List (BitVec 8)))
    (key : List (BitVec 8)) : PrivateKeyOutcome :=
  if key.length != order.length || GoLean.Crypto.Ecdh.isZero key then .invalid
  else match isLess key order with
    | .error message => .panic message
    | .ok false => .invalid
    | .ok true =>
      match baseMult key with
      | .error () =>
        .panic "crypto/ecdh: internal error: nistec ScalarBaseMult failed for a fixed-size input"
      | .ok point =>
        if point.length == 1 then
          .panic "crypto/ecdh: internal error: public key is the identity element"
        else .key curve key point

theorem newPrivateKey_wrongLength (curve : Nat) (order key : List (BitVec 8))
    (baseMult : List (BitVec 8) → Except Unit (List (BitVec 8)))
    (h : key.length ≠ order.length) :
    newPrivateKey curve order baseMult key = .invalid := by
  simp [newPrivateKey, h]

theorem newPrivateKey_order (curve : Nat) (order : List (BitVec 8))
    (baseMult : List (BitVec 8) → Except Unit (List (BitVec 8)))
    (fits : order.length ≤ 72) :
    newPrivateKey curve order baseMult order = .invalid := by
  simp [newPrivateKey, isLess_equal order fits]

end GoLean.Crypto.Internal.Fips140.Ecdh
