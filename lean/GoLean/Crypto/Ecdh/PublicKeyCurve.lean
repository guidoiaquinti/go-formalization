namespace GoLean.Crypto.Ecdh

inductive CurveValue where
  | nilInterface
  | nilNist
  | nilX25519
  | object (identity : Nat)

/-- Go 1.27.0 crypto/ecdh/ecdh.go:91–93 returns the stored interface.
An absent receiver panics. Object identities are symbolic tokens. -/
def publicKeyCurve (curve : Option CurveValue) : Except Unit CurveValue :=
  match curve with
  | none => .error ()
  | some value => .ok value

theorem publicKeyCurve_nil : publicKeyCurve none = .error () := rfl

theorem publicKeyCurve_stored (curve : CurveValue) :
    publicKeyCurve (some curve) = .ok curve := rfl

/-- Go 1.27.0 crypto/ecdh/ecdh.go:162–164 reads the stored interface. -/
def privateKeyCurve := publicKeyCurve

theorem privateKeyCurve_nil : privateKeyCurve none = .error () := rfl

theorem privateKeyCurve_stored (curve : CurveValue) :
    privateKeyCurve (some curve) = .ok curve := rfl

/-- Go 1.27.0 crypto/ecdh/ecdh.go:166–168 returns the stored pointer.
The outer option represents the receiver and the inner option its pointer. -/
def privateKeyPublicKey (key : Option (Option Nat)) : Except Unit (Option Nat) :=
  match key with
  | none => .error ()
  | some pointer => .ok pointer

theorem privateKeyPublicKey_nil : privateKeyPublicKey none = .error () := rfl

theorem privateKeyPublicKey_stored (pointer : Option Nat) :
    privateKeyPublicKey (some pointer) = .ok pointer := rfl

inductive PublicKeyInterface where
  | typedPublicKey (pointer : Option Nat)

/-- Go 1.27.0 crypto/ecdh/ecdh.go:172–174 wraps the pointer returned by
PublicKey in an interface with dynamic type *PublicKey, even if the pointer is nil. -/
def privateKeyPublic (key : Option (Option Nat)) : Except Unit PublicKeyInterface :=
  (privateKeyPublicKey key).map PublicKeyInterface.typedPublicKey

theorem privateKeyPublic_nil : privateKeyPublic none = .error () := rfl

theorem privateKeyPublic_typed (pointer : Option Nat) :
    privateKeyPublic (some pointer) = .ok (.typedPublicKey pointer) := rfl

end GoLean.Crypto.Ecdh
