namespace GoLean.Crypto.Internal.Fips140.Ecdh

inductive KeyFieldAddress where
  | publicKey (owner : Nat)

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:25–36 and
crypto/internal/fips140/ecdsa/ecdsa.go:24–35. The receiver
identity determines the address of its embedded public key. -/
def privateKeyPublicKey (receiver : Option Nat) : Except Unit KeyFieldAddress :=
  match receiver with
  | none => .error ()
  | some owner => .ok (.publicKey owner)

theorem privateKeyPublicKey_embedded (owner : Nat) :
    privateKeyPublicKey (some owner) = .ok (.publicKey owner) := rfl

theorem privateKeyPublicKey_nilReceiver :
    privateKeyPublicKey none = .error () := rfl

end GoLean.Crypto.Internal.Fips140.Ecdh
