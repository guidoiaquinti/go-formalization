import GoLean.Encoding.Json.ValueTokens

namespace GoLean.Encoding.Json.NumericTokenRepresentation

open ValueTokens (Bytes Raw Token)

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 encoding/json/jsontext/token.go:128.
A new decode buffer starts at offset zero and spans the supplied bytes. -/
def rawToken (bytes : Bytes) : Token := { raw := some ⟨bytes, 0, true⟩ }

private def stringToken (value : String) : Token := { text := ascii value }

private def zeroToken : Token := { raw := some ⟨[48], 9, true⟩ }

def magnitude (word : BitVec 64) : Nat := word.toNat % 2^63

def infinity : Nat := 0x7ff0000000000000

/-- Go 1.27.0 encoding/json/jsontext/token.go:175. -/
def floatToken (word : BitVec 64) : Token :=
  if word == 0 then zeroToken
  else if magnitude word > infinity then stringToken "NaN"
  else if magnitude word == infinity then
    stringToken (if word.getLsbD 63 then "-Infinity" else "Infinity")
  else { text := [102], word }

/-- Go 1.27.0 encoding/json/jsontext/token.go:162. Non-finite and zero values
use the shared binary64 token representations. -/
def float32Token (word : BitVec 32) : Token :=
  let abs := word.toNat % 2^31
  if abs == 0 then floatToken (if word.getLsbD 31 then 0x8000000000000000 else 0)
  else if abs > 0x7f800000 then stringToken "NaN"
  else if abs == 0x7f800000 then
    stringToken (if word.getLsbD 31 then "-Infinity" else "Infinity")
  else { text := [70], word := word.zeroExtend 64 }

def integralMagnitude (word : BitVec 64) : Nat :=
  let abs := magnitude word
  let exponent := abs / 2^52
  if exponent < 1023 then 0
  else
    let mantissa := 2^52 + abs % 2^52
    if exponent < 1075 then mantissa >>> (1075 - exponent)
    else mantissa <<< (exponent - 1075)

/-- Go 1.27.0 encoding/json/jsontext/token.go:510. -/
def f64toi64 (word : BitVec 64) : Int :=
  if magnitude word > infinity then 0
  else if word.getLsbD 63 then -(min (2^63) (integralMagnitude word) : Int)
  else min (2^63 - 1) (integralMagnitude word)

/-- Go 1.27.0 encoding/json/jsontext/token.go:589. -/
def f64tou64 (word : BitVec 64) : Nat :=
  if magnitude word > infinity || word.getLsbD 63 then 0
  else min (2^64 - 1) (integralMagnitude word)

theorem rawToken_empty : (rawToken []).raw = some ⟨[], 0, true⟩ := rfl

theorem floatToken_positiveZero : floatToken 0 = zeroToken := rfl

theorem float32Token_positiveZero : float32Token 0 = zeroToken := rfl

theorem f64toi64_negativeZero : f64toi64 0x8000000000000000 = 0 := by decide

theorem f64tou64_negativeZero : f64tou64 0x8000000000000000 = 0 := by decide

end GoLean.Encoding.Json.NumericTokenRepresentation
