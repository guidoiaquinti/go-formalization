import GoLean.Encoding.Json.Wire.NumberScan
import GoLean.Encoding.Json.Wire.Lexical
import GoLean.Encoding.Json.Wire.StringRead
import GoLean.Internal.Strconv.FloatRead
import GoLean.Strconv.ParseIntegers
import GoLean.Strconv.QuoteString

namespace GoLean.Encoding.Json.LegacyNumber

abbrev Bytes := List Nat

/-- Go 1.27.0 encoding/json/v2_decode.go:200. -/
def float64 (n : Bytes) := GoLean.Internal.Strconv.FloatRead.publicParseFloat n 64

/-- Go 1.27.0 encoding/json/v2_decode.go:205. -/
def int64 (n : Bytes) := GoLean.Strconv.ParseIntegers.publicParseInt 64 n 10 64

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

private def isNumber (input : Bytes) : Bool :=
  let (consumed,status) := Wire.NumberScan.consumeNumber input
  consumed == input.length && status == .ok

private def quoteNumbers (option : Bool) (container : Nat) (index : Nat) : Bool :=
  option || container == 123 && index % 2 == 0

/-- Go 1.27.0 encoding/json/v2_decode.go:212. Produces the bytes sent to
the encoder after checking the entire number spelling, or its syntax error. -/
def marshalJSONTo (n : Bytes) (option : Bool) (container index : Nat) : Except Bytes Bytes :=
  let num := if n.isEmpty then [48] else n
  let payload := if quoteNumbers option container index then 34 :: num ++ [34] else num
  if isNumber num then .ok payload
  else .error (ascii "cannot parse " ++ GoLean.Strconv.QuoteString.quote payload ++
    ascii " as JSON number: invalid syntax")

inductive Incoming where
  | value (raw : Bytes)
  | error (reason : Bytes)

inductive Failure where
  | semantic (kind : Nat) (raw : Bytes) (invalidNumber : Bool)
  | read (reason : Bytes)
  deriving DecidableEq

private def kind (raw : Bytes) : Nat :=
  let head := raw.headD 0
  if head == 45 || 48 ≤ head && head ≤ 57 then 48 else head

/-- Go 1.27.0 encoding/json/v2_decode.go:237. Models the number-specific
decisions after ReadValue supplies a complete value or a read error. -/
def unmarshalJSONFrom (before : Bytes) (incoming : Incoming) (option legacy : Bool)
    (container index : Nat) : Except Failure Bytes :=
  match incoming with
  | .error reason => .error (.read reason)
  | .value raw =>
    match kind raw with
    | 110 => .ok (if legacy then before else [])
    | 34 =>
      let verbatim := Wire.consumeSimpleString raw == raw.length
      let decoded := (Wire.StringRead.unquoteMayCopy raw verbatim).1
      if isNumber decoded then .ok decoded else .error (.semantic 34 raw true)
    | 48 =>
      if quoteNumbers option container index then .error (.semantic 48 [] false)
      else .ok raw
    | k => .error (.semantic k [] false)

theorem float64_negativeZero : float64 [45,48] = (9223372036854775808,none) := by decide

theorem int64_negativeZero : (int64 [45,48]).1 = 0 := rfl

theorem marshalJSONTo_emptyObjectName :
    marshalJSONTo [] false 123 0 = .ok [34,48,34] := rfl

theorem unmarshalJSONFrom_null_legacy (before : Bytes) (option : Bool) (container index : Nat) :
    unmarshalJSONFrom before (.value [110,117,108,108]) option true container index = .ok before :=
  rfl

end GoLean.Encoding.Json.LegacyNumber
