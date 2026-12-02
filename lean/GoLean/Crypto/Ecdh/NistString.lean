import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Ecdh

/-- Go 1.27.0 crypto/ecdh/nist.go:25–27 reads the stored name.
A missing receiver panics. The name is a byte string. -/
def nistCurveString (name : Option (List (BitVec 8))) : Except Unit (List (BitVec 8)) :=
  match name with
  | none => .error ()
  | some bytes => .ok bytes

theorem nistCurveString_nil : nistCurveString none = .error () := rfl

theorem nistCurveString_name (bytes : List (BitVec 8)) :
    nistCurveString (some bytes) = .ok bytes := rfl

/-- Go 1.27.0 crypto/ecdh/nist.go:165 returns the P-256 package singleton.
The token represents the identity of the stored receiver. -/
def p256 (singleton : Nat) : Option Nat := some singleton

theorem p256_returnsSingleton (identity : Nat) : p256 identity = some identity := rfl

/-- Go 1.27.0 crypto/ecdh/nist.go:188 returns the stored P-384 receiver. -/
def p384 (singleton : Nat) : Option Nat := some singleton

theorem p384_returnsSingleton (identity : Nat) : p384 identity = some identity := rfl

/-- Go 1.27.0 crypto/ecdh/nist.go:211 returns the stored P-521 receiver. -/
def p521 (singleton : Nat) : Option Nat := some singleton

theorem p521_returnsSingleton (identity : Nat) : p521 identity = some identity := rfl

end GoLean.Crypto.Ecdh
