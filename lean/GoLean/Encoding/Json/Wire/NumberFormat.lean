import GoLean.Encoding.Json.Wire.NumberScan
import GoLean.Strconv.FloatFormat

namespace GoLean.Encoding.Json.Wire.NumberFormat

open NumberScan (Status consumeNumber)
open GoLean.Strconv.FloatFormat (ftoa32 ftoa64 narrowWord)

abbrev Bytes := List Nat

def numberFormat (magnitude lower upper infinity : Nat) : Nat :=
  if magnitude != 0 && magnitude ≤ infinity &&
      (magnitude < lower || magnitude ≥ upper) then 101 else 102

private def cleanExponent (text : Bytes) : Bytes :=
  match text.reverse with
  | digit :: 48 :: 45 :: 101 :: rest => (digit :: 45 :: 101 :: rest).reverse
  | _ => text

/-- Go 1.27.0 encoding/json/internal/jsonwire/encode.go:213. -/
def appendFloat (dst : Bytes) (word : BitVec 64) (width : Nat) : Except String Bytes := do
  let (format, output) ←
    if width == 32 then
      let narrow := narrowWord word
      let format := numberFormat (narrow.toNat % 0x80000000) 0x358637bd 0x6258d727 0x7f800000
      pure (format, ftoa32 dst narrow format (-1))
    else if width == 64 then
      let format := numberFormat (word.toNat % 0x8000000000000000)
        0x3eb0c6f7a0b5ed8d 0x444b1ae4d6e2ef50 0x7ff0000000000000
      pure (format, ftoa64 dst word format (-1))
    else throw "strconv: illegal AppendFloat bitSize"
  return if format == 101 then cleanExponent output else output

/-- Go 1.27.0 encoding/json/jsontext/value.go:32. -/
def publicAppendFloat (dst : Bytes) (word : BitVec 64) (width : Nat) : Except String Bytes :=
  if width == 32 || width == 64 then appendFloat dst word width
  else .error "illegal AppendFloat bit size"

def canonicalWord (word : Nat) : Nat :=
  let sign := word / 0x8000000000000000
  let magnitude := word % 0x8000000000000000
  if magnitude == 0 then 0
  else if magnitude == 0x7ff0000000000000 then sign * 0x8000000000000000 + magnitude - 1
  else word

/-- Go 1.27.0 encoding/json/internal/jsonwire/encode.go:241. -/
def reformatNumber (dst src : Bytes) (ints floats : Bool) : Bytes × Nat × Status :=
  let (n, status) := consumeNumber src
  if status != .ok then (dst, n, status)
  else
    let raw := src.take n
    let canonical := if raw == [45, 48] then ints || floats
      else if raw.any ([46, 69, 101].contains ·) then floats else ints && n ≥ 16
    let output := if canonical then
      let word := (GoLean.Internal.Strconv.FloatRead.parseFloat raw 64).1
      (appendFloat dst (BitVec.ofNat 64 (canonicalWord word)) 64).toOption.getD dst
    else dst ++ raw
    (output, n, status)

theorem appendFloat_invalid (dst : Bytes) (word : BitVec 64) :
    appendFloat dst word 16 = .error "strconv: illegal AppendFloat bitSize" := rfl

theorem publicAppendFloat_invalid (dst : Bytes) (word : BitVec 64) :
    publicAppendFloat dst word 16 = .error "illegal AppendFloat bit size" := rfl

theorem reformatNumber_empty (dst : Bytes) (ints floats : Bool) :
    reformatNumber dst [] ints floats = (dst, 0, .eof) := rfl

theorem canonicalWord_negativeZero : canonicalWord 0x8000000000000000 = 0 := by decide

theorem canonicalWord_negativeInfinity : canonicalWord 0xfff0000000000000 = 0xffefffffffffffff := by decide

end GoLean.Encoding.Json.Wire.NumberFormat
