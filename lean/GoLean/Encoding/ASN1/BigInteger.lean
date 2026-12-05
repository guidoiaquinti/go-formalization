import GoLean.Encoding.ASN1.SignedInteger

namespace GoLean.Encoding.ASN1

private def magnitudeBytes (n : Nat) : List Nat :=
  if n = 0 then []
  else (List.range (n.log2 / 8 + 1)).reverse.map fun i => n / 256^i % 256

private def fromMagnitudeBytes (bytes : List Nat) : Nat :=
  bytes.foldl (fun value b => value*256+b) 0

/-- Go 1.27.0 marshal.go:195–225. A negative value complements the bytes
of its absolute value minus one. The first byte preserves the sign. -/
def makeBigInt : Option Int → Except String (List Nat)
  | none => .error "empty integer"
  | some value =>
    if value = 0 then .ok [0]
    else if value < 0 then
      let neg := (magnitudeBytes (-value-1).toNat).map (fun b => 255-b)
      if neg.headD 0 < 128 then .ok (255 :: neg) else .ok neg
    else
      let pos := magnitudeBytes value.toNat
      if pos.headD 0 ≥ 128 then .ok (0 :: pos) else .ok pos

/-- Go 1.27.0 asn1.go:138–155. Decode the complement and negate after
adding one for a negative representation. -/
def parseBigInt (bytes : List Nat) : Except String Int := do
  checkInteger bytes
  if bytes.headD 0 ≥ 128 then
    return -((fromMagnitudeBytes (bytes.map (fun b => 255-b)) : Int)+1)
  return (fromMagnitudeBytes bytes : Int)

/-- Go 1.27.0 asn1.go:120–132. -/
def parseInt32 (bytes : List Nat) : Except String Int := do
  checkInteger bytes
  let value ← parseInt64 bytes
  if value < -2147483648 || value > 2147483647 then throw "integer too large"
  return value

theorem makeBigInt_negativeOne : makeBigInt (some (-1)) = .ok [255] := rfl
theorem parseBigInt_negativeOne : parseBigInt [255] = .ok (-1) := rfl
theorem parseInt32_negativeOne : parseInt32 [255] = .ok (-1) := rfl

end GoLean.Encoding.ASN1
