import GoLean.Encoding.Json.NumericTokenRepresentation
import GoLean.Encoding.Json.Wire.NumberFormat
import GoLean.Encoding.Json.Wire.ParseCompare

namespace GoLean.Encoding.Json.NumericTokenAccessors

open ValueTokens (Token Raw Bytes tokenKind kindString normalize)
open GoLean.Internal.Strconv.FloatRead (Error parseFloat)
open GoLean.Strconv.FloatFormat (narrowWord)
open NumericTokenRepresentation (magnitude infinity f64toi64 f64tou64)
open GoLean.Math.Big.RatIEEE (ratFloat64)

abbrev Observation (α : Type) := Except Bytes (α × Option Bytes)

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

private def badKind (t : Token) : Bytes :=
  match tokenKind t with
  | .ok kind => ascii "invalid JSON token kind: " ++ kindString kind
  | .error panic => panic

private def widen32 (word : BitVec 64) : BitVec 64 :=
  let raw := word.toNat
  let sign := if raw ≥ 2^31 then 2^63 else 0
  let e := raw / 2^23 % 256
  let m := raw % 2^23
  let abs := if e != 0 then (e + 896) * 2^52 + m*2^29
    else if m == 0 then 0
    else (874 + m.log2)*2^52 + (m - 2^m.log2)*2^(52-m.log2)
  BitVec.ofNat 64 (sign + abs)

private def kindIsNumber (r : Raw) : Bool := normalize (r.bytes.head?.getD 0) == 48

private def code (t : Token) : Nat := t.text.head?.getD 0

private def isTypedNumber (t : Token) : Bool := t.raw.isNone && t.word != 0

private def integerFloat (value : Int) : BitVec 64 := BitVec.ofNat 64 (ratFloat64 ⟨value, 1⟩).1

private def typedFloat (t : Token) : BitVec 64 :=
  match code t with
  | 70 => widen32 t.word
  | 102 => t.word
  | 105 => integerFloat t.word.toInt
  | _ => integerFloat t.word.toNat

/-- Go 1.27.0 encoding/json/jsontext/token.go:324. Raw numeric bytes
are read directly; other kinds are checked through Token.Kind. -/
def appendNumber (t : Token) (dst : Bytes) (ints floats : Bool) : Except Bytes Bytes :=
  match t.raw with
  | some raw =>
    if kindIsNumber raw then
      .ok (Wire.NumberFormat.reformatNumber dst raw.bytes ints floats).1
    else .error (badKind t)
  | none =>
    if !isTypedNumber t then .error (badKind t)
    else if code t == 105 then .ok (dst ++ (GoLean.Strconv.integerFormatInt t.word 10).getD [])
    else if code t == 117 then .ok (dst ++ (GoLean.Strconv.integerFormatUint t.word 10).getD [])
    else if code t == 70 || code t == 102 then
      .ok ((Wire.NumberFormat.appendFloat dst (typedFloat t) (if code t == 70 then 32 else 64)).toOption.getD dst)
    else .error (badKind t)

private def numberText (t : Token) : Bytes := (appendNumber t [] false false).toOption.getD []

private def numericError (t : Token) (accessor : String) : Error → Option Bytes
  | .ok => none
  | failure =>
    let reason := if failure == .range then "value out of range" else "invalid syntax"
    some (ascii "jsontext.Token(" ++ numberText t ++ ascii (")." ++ accessor ++ " error: " ++ reason))

private def specialFloat (t : Token) : Observation (BitVec 64) :=
  if (tokenKind t).toOption == some 34 then
    match (ValueTokens.tokenString t).toOption.getD [] with
    | [78, 97, 78] => .ok (0x7ff8000000000001, none)
    | [73, 110, 102, 105, 110, 105, 116, 121] => .ok (0x7ff0000000000000, none)
    | [45, 73, 110, 102, 105, 110, 105, 116, 121] => .ok (0xfff0000000000000, none)
    | _ => .error (badKind t)
  else .error (badKind t)

/-- Go 1.27.0 encoding/json/jsontext/token.go:391, for widths 32 and 64. -/
def tokenFloatAt (t : Token) (size : Int) : Observation (BitVec 64) :=
  match t.raw with
  | some raw =>
    if !raw.valid then .error (badKind t)
    else if kindIsNumber raw then
      let (word, issue) := parseFloat raw.bytes size
      .ok (BitVec.ofNat 64 word, numericError t "Float" issue)
    else specialFloat t
  | none =>
    if isTypedNumber t then
      let word := typedFloat t
      let overflows := code t == 102 && size == 32 && magnitude word < infinity &&
        (narrowWord word).toNat % 2^31 == 0x7f800000
      .ok (word, numericError t "Float" (if overflows then .range else .ok))
    else specialFloat t

def tokenFloat32 (t : Token) : Observation (BitVec 32) :=
  (tokenFloatAt t 32).map fun (word, issue) => (narrowWord word, issue)

def tokenFloat (t : Token) : Observation (BitVec 64) := tokenFloatAt t 64

private def fractional (word : BitVec 64) : Bool :=
  match GoLean.Go.Constant.makeFloat64 word with
  | some rational => rational.d != 1
  | none => false

private def maxSigned : Nat := 2^63 - 1
private def maxUnsigned : Nat := 2^64 - 1

def tokenInt (t : Token) : Observation Int :=
  let finish value issue := Except.ok (value, numericError t "Int" issue)
  match t.raw with
  | some raw =>
    if !raw.valid || !kindIsNumber raw then .error (badKind t)
    else
      let negative := raw.bytes.head? == some 45
      let maximum := if negative then 2^63 else maxSigned
      let (value, ok) := Wire.parseUint (if negative then raw.bytes.drop 1 else raw.bytes)
      let withSign := fun (abs : Nat) => if negative then -Int.ofNat abs else Int.ofNat abs
      if value > maximum then finish (withSign maximum) .range
      else if ok then finish (withSign value) .ok
      else finish (f64toi64 (BitVec.ofNat 64 (parseFloat raw.bytes 64).1)) .syntax
  | none =>
    if !isTypedNumber t then .error (badKind t)
    else if code t == 105 then finish t.word.toInt .ok
    else if code t == 117 then finish (min t.word.toNat maxSigned) (if t.word.toNat > maxSigned then .range else .ok)
    else
      let word := typedFloat t
      let overflow := magnitude word > 0x43e0000000000000
      finish (f64toi64 word) (if fractional word then .syntax else if overflow then .range else .ok)

def tokenUint (t : Token) : Observation Nat :=
  let finish value issue := Except.ok (value, numericError t "Uint" issue)
  match t.raw with
  | some raw =>
    if !raw.valid || !kindIsNumber raw then .error (badKind t)
    else
      let (value, ok) := Wire.parseUint raw.bytes
      if ok then finish value .ok
      else if value == maxUnsigned then finish maxUnsigned .range
      else finish (f64tou64 (BitVec.ofNat 64 (parseFloat raw.bytes 64).1)) .syntax
  | none =>
    if !isTypedNumber t then .error (badKind t)
    else if code t == 117 then finish t.word.toNat .ok
    else if code t == 105 then finish t.word.toInt.toNat (if t.word.getLsbD 63 then .syntax else .ok)
    else
      let word := typedFloat t
      let issue := if fractional word || word.getLsbD 63 then Error.syntax
        else if magnitude word > 0x43f0000000000000 then Error.range else Error.ok
      finish (f64tou64 word) issue

theorem appendNumber_emptyKind : appendNumber {} [] false false = .error (ascii "invalid JSON token kind: invalid") := rfl

theorem tokenFloatAt_wraps (t : Token) : tokenFloatAt t 64 = tokenFloat t := rfl

theorem tokenFloat32_wraps (t : Token) :
    tokenFloat32 t = (tokenFloatAt t 32).map (fun (word, issue) => (narrowWord word, issue)) := rfl

theorem tokenFloat_wraps (t : Token) : tokenFloat t = tokenFloatAt t 64 := rfl

theorem tokenInt_emptyKind : tokenInt {} = .error (ascii "invalid JSON token kind: invalid") := rfl

theorem tokenUint_emptyKind : tokenUint {} = .error (ascii "invalid JSON token kind: invalid") := rfl

end GoLean.Encoding.Json.NumericTokenAccessors
