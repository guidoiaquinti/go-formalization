import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Ecdsa

private def readDER (expected : BitVec 8) (bytes : List (BitVec 8)) :
    Option (List (BitVec 8) × List (BitVec 8)) := do
  let tag :: length :: rest := bytes | none
  if tag != expected then none else
    let (size, body) ← if length.toNat < 128 then some (length.toNat, rest) else do
      let width := length.toNat - 128
      if width == 0 || width > 4 || width > rest.length then none else
        let digits := rest.take width
        let size := digits.foldl (fun n b => n * 256 + b.toNat) 0
        if digits.headD 0 == 0 || size < 128 || size + 2 + width ≥ 2^32 then none
        else some (size, rest.drop width)
    if size > body.length then none else some (body.take size, body.drop size)

private def readUnsignedInteger (bytes : List (BitVec 8)) :
    Option (List (BitVec 8) × List (BitVec 8)) := do
  let (body, rest) ← readDER 2 bytes
  match body with
  | [] => none
  | b :: tail =>
    if b.getLsbD 7 then none else
      if b == 0 && !tail.isEmpty then
        if (tail.headD 0).getLsbD 7 then some (tail, rest) else none
      else some (body, rest)

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:552–563 and the vendored
cryptobyte DER and unsigned INTEGER readers. -/
def parseSignature (bytes : List (BitVec 8)) : Option (List (BitVec 8) × List (BitVec 8)) := do
  let (body, []) ← readDER 0x30 bytes | none
  let (r, rest) ← readUnsignedInteger body
  let (s, []) ← readUnsignedInteger rest | none
  return (r, s)

theorem parseSignature_zero : parseSignature [0x30, 6, 2, 1, 0, 2, 1, 0] =
    some ([0], [0]) := rfl

theorem parseSignature_trailing (b : BitVec 8) :
    parseSignature [0x30, 6, 2, 1, 0, 2, 1, 0, b] = none := rfl

private def readSignedInteger (bytes : List (BitVec 8)) :
    Option (Int × List (BitVec 8)) := do
  let (body, rest) ← readDER 2 bytes
  let first :: tail := body | none
  let negative := first.getLsbD 7
  if let second :: _ := tail then
    if (first == 0 && !second.getLsbD 7) || (first == 255 && second.getLsbD 7) then
      return ← none
  let unsigned := body.foldl (fun value byte => value * 256 + byte.toNat) 0
  let value := if negative then (Int.ofNat unsigned) - Int.ofNat (256^body.length) else Int.ofNat unsigned
  return (value, rest)

/-- Go 1.27.0 crypto/ecdsa/ecdsa_legacy.go:69–86. The ASN.1 signer result
is supplied; the wrapper reads exactly two signed INTEGERs into big.Int. -/
def sign (signed : Except String (List (BitVec 8))) : Except String (Int × Int) := do
  let raw ← signed
  let invalid := "invalid ASN.1 from SignASN1"
  let some (body, []) := readDER 0x30 raw | throw invalid
  let some (r, remainder) := readSignedInteger body | throw invalid
  let some (s, []) := readSignedInteger remainder | throw invalid
  return (r, s)

theorem sign_propagates (err : String) : sign (.error err) = .error err := rfl

theorem sign_readsSigned :
    sign (.ok [0x30, 6, 2, 1, 0xff, 2, 1, 7]) = .ok (-1, 7) := rfl

theorem sign_rejectsTrailing (byte : BitVec 8) :
    sign (.ok [0x30, 6, 2, 1, 1, 2, 1, 7, byte]) =
      .error "invalid ASN.1 from SignASN1" := rfl

end GoLean.Crypto.Ecdsa
