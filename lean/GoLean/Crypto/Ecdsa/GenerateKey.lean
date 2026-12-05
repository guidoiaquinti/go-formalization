import GoLean.Crypto.Ecdsa.PrivateKeyBytes

namespace GoLean.Crypto.Ecdsa

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:345–366. The curve tag denotes
Params() identity. Backend outcomes include key conversion and errors. -/
def generateKey (boring defaultReader : Bool) (curve : ScalarCurve)
    (native : Nat → Except String α) (boringKey legacyKey : Except String α) :
    Except String α :=
  if boring && defaultReader then boringKey
  else if curve.bits = 0 then legacyKey
  else native curve.bits

theorem generateKey_native (defaultReader : Bool) (curve : ScalarCurve)
    (supported : curve.bits ≠ 0) (native : Nat → Except String α)
    (boringKey legacyKey : Except String α) :
    generateKey false defaultReader curve native boringKey legacyKey = native curve.bits := by
  simp [generateKey, supported]

theorem generateKey_legacy (defaultReader : Bool) (native : Nat → Except String α)
    (boringKey legacyKey : Except String α) :
    generateKey false defaultReader .unsupported native boringKey legacyKey = legacyKey := rfl

end GoLean.Crypto.Ecdsa
