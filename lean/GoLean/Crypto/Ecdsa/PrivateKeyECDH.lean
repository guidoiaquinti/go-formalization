import GoLean.Crypto.Ecdsa.CurveToECDH
import GoLean.Crypto.Ecdsa.PrivateKeyBytes

namespace GoLean.Crypto.Ecdsa

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:185–195. The ECDH constructor accepts
the already validated fixed-width scalar and retains its contents. -/
def privateKeyECDH (curve : ScalarCurve) (d : Int) (coordinateError : Option String) (onCurve : Bool) :
    Except String (Nat × List Nat) := do
  let identity := match curve with
    | .p256 => CurveIdentity.p256
    | .p384 => .p384
    | .p521 => .p521
    | .p224 | .unsupported => .other
  let some selected := curveToECDH identity | throw "unsupported ECDH curve"
  let bytes ← privateKeyBytes curve d coordinateError onCurve
  return (selected, bytes)

theorem privateKeyECDH_p224 (d : Int) (coordinateError : Option String) (onCurve : Bool) :
    privateKeyECDH .p224 d coordinateError onCurve = .error "unsupported ECDH curve" := rfl

theorem privateKeyECDH_p256 (d : Int) (coordinateError : Option String) (onCurve : Bool) :
    privateKeyECDH .p256 d coordinateError onCurve = (privateKeyBytes .p256 d coordinateError onCurve).map
      (fun bytes => (256, bytes)) := by
  simp [privateKeyECDH, curveToECDH]
  cases privateKeyBytes .p256 d coordinateError onCurve <;> rfl

theorem privateKeyECDH_p384 (d : Int) (coordinateError : Option String) (onCurve : Bool) :
    privateKeyECDH .p384 d coordinateError onCurve = (privateKeyBytes .p384 d coordinateError onCurve).map
      (fun bytes => (384, bytes)) := by
  simp [privateKeyECDH, curveToECDH]
  cases privateKeyBytes .p384 d coordinateError onCurve <;> rfl

theorem privateKeyECDH_p521 (d : Int) (coordinateError : Option String) (onCurve : Bool) :
    privateKeyECDH .p521 d coordinateError onCurve = (privateKeyBytes .p521 d coordinateError onCurve).map
      (fun bytes => (521, bytes)) := by
  simp [privateKeyECDH, curveToECDH]
  cases privateKeyBytes .p521 d coordinateError onCurve <;> rfl

end GoLean.Crypto.Ecdsa
