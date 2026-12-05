import GoLean.Crypto.Ecdsa.PrivateKeyBytes

namespace GoLean.Crypto.Ecdsa

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:391–415. The curve tag denotes the
identity of Params(), with unsupported tags routed to legacy signing.
The backend results abstract key conversion, randomness and DER output. -/
def signASN1 (hashLength : Nat) (boring defaultReader : Bool) (curve : ScalarCurve)
    (nativeSign : Nat → Except String α) (boringSign legacySign : Except String α) :
    Except String α :=
  if hashLength = 0 then .error "ecdsa: hash cannot be empty"
  else if boring && defaultReader then boringSign
  else if curve.bits = 0 then legacySign
  else nativeSign curve.bits

theorem signASN1_empty (boring defaultReader : Bool) (curve : ScalarCurve)
    (nativeSign : Nat → Except String α) (boringSign legacySign : Except String α) :
    signASN1 0 boring defaultReader curve nativeSign boringSign legacySign =
      .error "ecdsa: hash cannot be empty" := rfl

theorem signASN1_native (hashLength : Nat) (nonempty : hashLength ≠ 0) (defaultReader : Bool)
    (curve : ScalarCurve) (supported : curve.bits ≠ 0)
    (nativeSign : Nat → Except String α) (boringSign legacySign : Except String α) :
    signASN1 hashLength false defaultReader curve nativeSign boringSign legacySign =
      nativeSign curve.bits := by
  simp [signASN1, nonempty, supported]

theorem signASN1_legacy (hashLength : Nat) (nonempty : hashLength ≠ 0) (defaultReader : Bool)
    (nativeSign : Nat → Except String α) (boringSign legacySign : Except String α) :
    signASN1 hashLength false defaultReader .unsupported nativeSign boringSign legacySign = legacySign := by
  simp [signASN1, nonempty, ScalarCurve.bits]

end GoLean.Crypto.Ecdsa
