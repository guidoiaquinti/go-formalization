namespace GoLean.Crypto.Ecdsa

inductive VerifyASN1Parameters where
  | p224 | p256 | p384 | p521 | legacy

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:509–533. The curve parameter tag denotes
the pointer identity of Params(). The backend callbacks include key and
signature validation as well as the cryptographic verification. -/
def verifyASN1 (hashLength : Nat) (boring : Bool)
    (parameters : VerifyASN1Parameters) (fips : Nat → Bool)
    (boringVerify legacyVerify : Bool) : Bool :=
  if hashLength = 0 then false
  else if boring then boringVerify
  else match parameters with
    | .p224 => fips 224
    | .p256 => fips 256
    | .p384 => fips 384
    | .p521 => fips 521
    | .legacy => legacyVerify

theorem verifyASN1_empty (boring : Bool) (parameters : VerifyASN1Parameters)
    (fips : Nat → Bool) (boringVerify legacyVerify : Bool) :
    verifyASN1 0 boring parameters fips boringVerify legacyVerify = false := rfl

theorem verifyASN1_native (hashLength : Nat) (nonempty : hashLength ≠ 0)
    (fips : Nat → Bool) (boringVerify legacyVerify : Bool) :
    verifyASN1 hashLength false .p224 fips boringVerify legacyVerify = fips 224 ∧
    verifyASN1 hashLength false .p256 fips boringVerify legacyVerify = fips 256 ∧
    verifyASN1 hashLength false .p384 fips boringVerify legacyVerify = fips 384 ∧
    verifyASN1 hashLength false .p521 fips boringVerify legacyVerify = fips 521 ∧
    verifyASN1 hashLength false .legacy fips boringVerify legacyVerify = legacyVerify := by
  simp [verifyASN1, nonempty]

end GoLean.Crypto.Ecdsa
