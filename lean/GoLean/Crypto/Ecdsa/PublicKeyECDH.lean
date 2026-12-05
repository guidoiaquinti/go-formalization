import GoLean.Crypto.Ecdsa.CurveToECDH
import GoLean.Crypto.Ecdsa.PublicKeyBytes

namespace GoLean.Crypto.Ecdsa

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:63–73. The ECDH constructor accepts
the already validated uncompressed encoding and retains its contents. -/
def publicKeyECDH (curve : ScalarCurve) (x y : Int) (onCurve : Bool) :
    Except String (Nat × List Nat) := do
  let identity := match curve with
    | .p256 => CurveIdentity.p256
    | .p384 => .p384
    | .p521 => .p521
    | .p224 | .unsupported => .other
  let some selected := curveToECDH identity | throw "unsupported ECDH curve"
  let bytes ← publicKeyBytes curve x y onCurve
  return (selected, bytes)

theorem publicKeyECDH_p224 (x y : Int) (onCurve : Bool) :
    publicKeyECDH .p224 x y onCurve = .error "unsupported ECDH curve" := rfl

theorem publicKeyECDH_p256 (x y : Int) (onCurve : Bool) :
    publicKeyECDH .p256 x y onCurve = (publicKeyBytes .p256 x y onCurve).map
      (fun bytes => (256, bytes)) := by
  simp [publicKeyECDH, curveToECDH]
  cases publicKeyBytes .p256 x y onCurve <;> rfl

theorem publicKeyECDH_p384 (x y : Int) (onCurve : Bool) :
    publicKeyECDH .p384 x y onCurve = (publicKeyBytes .p384 x y onCurve).map
      (fun bytes => (384, bytes)) := by
  simp [publicKeyECDH, curveToECDH]
  cases publicKeyBytes .p384 x y onCurve <;> rfl

theorem publicKeyECDH_p521 (x y : Int) (onCurve : Bool) :
    publicKeyECDH .p521 x y onCurve = (publicKeyBytes .p521 x y onCurve).map
      (fun bytes => (521, bytes)) := by
  simp [publicKeyECDH, curveToECDH]
  cases publicKeyBytes .p521 x y onCurve <;> rfl

end GoLean.Crypto.Ecdsa
