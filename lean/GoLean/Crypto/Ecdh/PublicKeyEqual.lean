import GoLean.Crypto.Internal.Fips140.SubtleSlices

namespace GoLean.Crypto.Ecdh

structure KeyEqualityView where
  curve : Nat
  encoding : List (BitVec 8)

/-- Go 1.27.0 crypto/ecdh/ecdh.go:82–89. Curve interface identities are
tokens. The outer right option records whether the type assertion succeeded
and the inner option whether the asserted pointer is nonnil. -/
def publicKeyEqual (left : Option KeyEqualityView) (right : Option (Option KeyEqualityView)) :
    Except Unit Bool :=
  match left, right with
  | _, none => .ok false
  | some a, some (some b) =>
    .ok (a.curve == b.curve &&
      GoLean.Crypto.Internal.Fips140.SubtleSlices.constantTimeCompare a.encoding b.encoding == 1)
  | _, _ => .error ()

theorem publicKeyEqual_wrongType (left : Option KeyEqualityView) :
    publicKeyEqual left none = .ok false := rfl

theorem publicKeyEqual_iff (a b : KeyEqualityView) :
    publicKeyEqual (some a) (some (some b)) = .ok true ↔
      a.curve = b.curve ∧ a.encoding = b.encoding := by
  simp [publicKeyEqual, Bool.and_eq_true,
    GoLean.Crypto.Internal.Fips140.SubtleSlices.constantTimeCompare_equal]

/-- Go 1.27.0 crypto/ecdh/ecdh.go:153–160 uses the same predicate
with a *PrivateKey assertion and private encoding bytes. -/
def privateKeyEqual := publicKeyEqual

theorem privateKeyEqual_wrongType (left : Option KeyEqualityView) :
    privateKeyEqual left none = .ok false := rfl

theorem privateKeyEqual_iff (a b : KeyEqualityView) :
    privateKeyEqual (some a) (some (some b)) = .ok true ↔
      a.curve = b.curve ∧ a.encoding = b.encoding :=
  publicKeyEqual_iff a b

end GoLean.Crypto.Ecdh
