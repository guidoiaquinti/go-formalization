import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Ecdsa

private def lengthBytes : Nat → Nat → List (BitVec 8)
  | 0, _ => []
  | fuel + 1, n =>
    if n == 0 then [] else BitVec.ofNat 8 n :: lengthBytes fuel (n / 256)

private def derLength (n : Nat) : List (BitVec 8) :=
  if n < 128 then [BitVec.ofNat 8 n]
  else
    let bytes := (lengthBytes (n.log2 + 1) n).reverse
    BitVec.ofNat 8 (128 + bytes.length) :: bytes

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:488–501. Models appending to a
healthy, growable builder. The builder owns DER length framing. -/
def addASN1IntBytes (input : List (BitVec 8)) : Except String (List (BitVec 8)) :=
  match input.dropWhile (· == 0) with
  | [] => .error "invalid integer"
  | b :: rest =>
    let body := if b.getLsbD 7 then 0 :: b :: rest else b :: rest
    .ok (2 :: derLength body.length ++ body)

theorem addASN1IntBytes_leadingZero (input : List (BitVec 8)) :
    addASN1IntBytes (0 :: input) = addASN1IntBytes input := rfl

theorem addASN1IntBytes_zero : addASN1IntBytes [] = .error "invalid integer" := rfl

end GoLean.Crypto.Ecdsa

namespace GoLean.Crypto.Ecdsa

/-- Go 1.27.0 crypto/ecdsa/ecdsa.go:477–484. Encode the two positive
integers in argument order and wrap their encodings in a DER SEQUENCE. -/
def encodeSignature (r s : List (BitVec 8)) : Except String (List (BitVec 8)) := do
  let first ← addASN1IntBytes r
  let second ← addASN1IntBytes s
  let body := first ++ second
  return 0x30 :: derLength body.length ++ body

theorem encodeSignature_zeroFirst (s : List (BitVec 8)) :
    encodeSignature [] s = .error "invalid integer" := rfl

theorem encodeSignature_leadingZero (r s : List (BitVec 8)) :
    encodeSignature (0 :: r) (0 :: s) = encodeSignature r s := rfl

end GoLean.Crypto.Ecdsa
