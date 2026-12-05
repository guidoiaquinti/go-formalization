namespace GoLean.Crypto.Ecdsa

inductive CurveIdentity where
  | p256 | p384 | p521 | other

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:197–208. The three recognized
elliptic singleton identities select their corresponding ECDH singletons. -/
def curveToECDH : CurveIdentity → Option Nat
  | .p256 => some 256
  | .p384 => some 384
  | .p521 => some 521
  | .other => none

theorem curveToECDH_routes :
    curveToECDH .p256 = some 256 ∧ curveToECDH .p384 = some 384 ∧
      curveToECDH .p521 = some 521 ∧ curveToECDH .other = none :=
  ⟨rfl, rfl, rfl, rfl⟩

end GoLean.Crypto.Ecdsa
