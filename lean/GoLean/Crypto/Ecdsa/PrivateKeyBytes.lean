namespace GoLean.Crypto.Ecdsa

inductive ScalarCurve where
  | p224 | p256 | p384 | p521 | unsupported

def ScalarCurve.order : ScalarCurve → Nat
  | .p224 => 0xffffffffffffffffffffffffffff16a2e0b8f03e13dd29455c5c2a3d
  | .p256 => 0xffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551
  | .p384 => 0xffffffffffffffffffffffffffffffffffffffffffffffffc7634d81f4372ddf581a0db248b0a77aecec196accc52973
  | .p521 => 0x01fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa51868783bf2f966b7fcc0148f709a5d03bb5c9b8899c47aebb6fb71e91386409
  | .unsupported => 0

def ScalarCurve.bits : ScalarCurve → Nat
  | .p224 => 224
  | .p256 => 256
  | .p384 => 384
  | .p521 => 521
  | .unsupported => 0

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:285–305, 591–636 and
crypto/internal/fips140/ecdsa/ecdsa.go:163–180. The coordinate error
summarizes the affine encoding check. The point validity flag summarizes
the later curve membership check. -/
def privateKeyBytes (curve : ScalarCurve) (d : Int)
    (coordinateError : Option String) (pointValid : Bool) : Except String (List Nat) := do
  let bits := curve.bits
  if bits = 0 then throw "unsupported"
  if let some err := coordinateError then throw err
  if d.natAbs ≥ 2^bits then throw "too large"
  if d ≤ 0 then throw "nonpositive"
  if !pointValid then throw "invalid point"
  if d.toNat ≥ curve.order then throw "out of range"
  let width := (bits + 7) / 8
  return (List.range width).map fun i => (d.toNat >>> (8 * (width - 1 - i))) % 256

theorem privateKeyBytes_unsupported (d : Int) (coordinateError : Option String)
    (pointValid : Bool) :
    privateKeyBytes .unsupported d coordinateError pointValid = .error "unsupported" := rfl

theorem privateKeyBytes_valid (curve : ScalarCurve) (d : Int)
    (supported : curve.bits ≠ 0) (fits : d.natAbs < 2^curve.bits)
    (positive : 0 < d) (inRange : d.toNat < curve.order) :
    privateKeyBytes curve d none true = .ok
      ((List.range ((curve.bits + 7) / 8)).map fun i =>
        (d.toNat >>> (8 * ((curve.bits + 7) / 8 - 1 - i))) % 256) := by
  simp [privateKeyBytes, supported, Nat.not_le.mpr fits, Int.not_le.mpr positive,
    Nat.not_le.mpr inRange] <;> rfl

theorem privateKeyBytes_width (curve : ScalarCurve) (d : Int)
    (supported : curve.bits ≠ 0) (fits : d.natAbs < 2^curve.bits)
    (positive : 0 < d) (inRange : d.toNat < curve.order) (bytes : List Nat)
    (encoded : privateKeyBytes curve d none true = .ok bytes) :
    bytes.length = (curve.bits + 7) / 8 := by
  rw [privateKeyBytes_valid curve d supported fits positive inRange] at encoded
  cases encoded
  simp

theorem privateKeyBytes_rejectsOrder (curve : ScalarCurve) (d : Int)
    (supported : curve.bits ≠ 0) (fits : d.natAbs < 2^curve.bits)
    (positive : 0 < d) (outOfRange : d.toNat ≥ curve.order) :
    privateKeyBytes curve d none true = .error "out of range" := by
  simp [privateKeyBytes, supported, Nat.not_le.mpr fits, Int.not_le.mpr positive, outOfRange]
  rfl

end GoLean.Crypto.Ecdsa
