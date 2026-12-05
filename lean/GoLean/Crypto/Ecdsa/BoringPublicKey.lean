namespace GoLean.Crypto.Ecdsa

/-- Go 1.27.0 crypto/ecdsa/notboring.go:11–13. The non-BoringCrypto
stub ignores the argument and panics before producing a key or error. -/
def boringPublicKey (_present : Bool) : String := "boringcrypto: not available"

theorem boringPublicKey_panics (present : Bool) :
    boringPublicKey present = "boringcrypto: not available" := rfl

/-- Go 1.27.0 crypto/ecdsa/notboring.go:14–16 uses the same stub panic. -/
def boringPrivateKey := boringPublicKey

theorem boringPrivateKey_panics (present : Bool) :
    boringPrivateKey present = "boringcrypto: not available" := rfl

end GoLean.Crypto.Ecdsa
