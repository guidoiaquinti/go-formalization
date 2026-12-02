namespace GoLean.Crypto.Ecdh

/-- Go 1.27.0 crypto/ecdh/x25519.go:33–35. The label is constant.
The Boolean records whether the receiver is present. -/
def x25519CurveString (_ : Bool) : String := "X25519"

theorem x25519CurveString_label (present : Bool) : x25519CurveString present = "X25519" := rfl

/-- Go 1.27.0 crypto/ecdh/x25519.go:22–31 returns the package-level
X25519 object. The token represents that object's identity. -/
def x25519 (singleton : Nat) : Option Nat := some singleton

theorem x25519_returnsSingleton (identity : Nat) :
    x25519 identity = some identity := rfl

end GoLean.Crypto.Ecdh
