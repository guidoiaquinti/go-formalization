namespace GoLean.Crypto.Ecdsa

private def equalMagnitude (a b : Int) : Bool := a.natAbs == b.natAbs

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:228–230. Comparing the
canonical unsigned encodings is equivalent to comparing magnitudes. -/
def bigIntEqual (a b : Option Int) : Except Unit Bool :=
  match a, b with
  | some x, some y => .ok (equalMagnitude x y)
  | _, _ => .error ()

theorem bigIntEqual_iff (a b : Int) :
    bigIntEqual (some a) (some b) = .ok true ↔ a.natAbs = b.natAbs := by
  simp [bigIntEqual, equalMagnitude]

theorem bigIntEqual_nilLeft (b : Option Int) :
    bigIntEqual none b = .error () := by cases b <;> rfl

structure PublicKeyView where
  x : Int
  y : Int
  curve : Nat

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:80–90 and bigIntEqual. For
nonnil coordinates, big.Int.Bytes represents the absolute value. Curve
tokens represent comparable interface identities. -/
def publicKeyEqual (a : PublicKeyView) (b : Option PublicKeyView) : Bool :=
  match b with
  | none => false
  | some b => equalMagnitude a.x b.x && equalMagnitude a.y b.y && a.curve == b.curve

theorem publicKeyEqual_iff (a b : PublicKeyView) :
    publicKeyEqual a (some b) = true ↔
      (a.x.natAbs = b.x.natAbs ∧ a.y.natAbs = b.y.natAbs) ∧ a.curve = b.curve := by
  simp [publicKeyEqual, equalMagnitude, Bool.and_eq_true]

end GoLean.Crypto.Ecdsa
