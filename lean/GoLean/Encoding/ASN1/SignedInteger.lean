namespace GoLean.Encoding.ASN1

/-- Go 1.27.0 asn1.go:82–93. A second byte is needed to tell whether
the first is redundant sign extension. -/
def checkInteger : List Nat → Except String Unit
  | [] => .error "empty integer"
  | [_] => .ok ()
  | a :: b :: _ =>
    if (a = 0 && b < 128) || (a = 255 && b ≥ 128) then
      .error "integer not minimally-encoded"
    else .ok ()

/-- Go 1.27.0 asn1.go:97–117. Subtracting the encodable unsigned range
from a negative representation has the effect of sign extension. -/
def parseInt64 (bytes : List Nat) : Except String Int := do
  checkInteger bytes
  if bytes.length > 8 then throw "integer too large"
  let word : Nat := bytes.foldl (fun value b => value*256+b) 0
  let value : Int := word
  if bytes.headD 0 ≥ 128 then return value - 256^bytes.length
  return value

private def signedLength (value : Int) : Nat → Nat
  | 0 => 1
  | fuel + 1 =>
    if -128 ≤ value && value ≤ 127 then 1
    else signedLength (value / 256) fuel + 1

/-- Go 1.27.0 marshal.go:142–156. Inputs fit signed 64 bits. -/
def int64EncoderLen (value : Int) : Nat := signedLength value 7

/-- Go 1.27.0 marshal.go:158–164. High byte first, with two's complement. -/
def int64EncoderEncode (value : Int) : List Nat :=
  (List.range (int64EncoderLen value)).reverse.map fun i =>
    ((value / (256:Int)^i) % 256).toNat

theorem checkInteger_single (byte : Nat) : checkInteger [byte] = .ok () := rfl
theorem parseInt64_negativeOne : parseInt64 [255] = .ok (-1) := rfl
theorem int64EncoderLen_single (value : Int) (lo : -128 ≤ value) (hi : value ≤ 127) :
    int64EncoderLen value = 1 := by
  simp [int64EncoderLen, signedLength, lo, hi]
theorem int64EncoderEncode_length (value : Int) :
    (int64EncoderEncode value).length = int64EncoderLen value := by
  simp [int64EncoderEncode]

end GoLean.Encoding.ASN1
