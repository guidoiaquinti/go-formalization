import GoLean.Encoding.Json.TokenStack

namespace GoLean.Encoding.Json

open TokenStack

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L608-L632
def countEncoderDelimWhitespace (m : Machine) (colonSpace commaSpace multiline : Bool)
    (leading indent : Nat) : Nat :=
  let next := BitVec.ofNat 8 34
  let delim := needDelim m next
  let count := if delim > 0 then 1 else 0
  if delim == 58 then count + (if colonSpace then 1 else 0)
  else
    let count := count + (if delim == 44 && commaSpace then 1 else 0)
    let depth := needIndent m next
    if multiline && depth > 0 then count + 1 + leading + (depth - 1) * indent
    else count

theorem countEncoderDelimWhitespace_colon (m : Machine) (colon comma multi : Bool)
    (leading indent : Nat) (h : needDelim m (BitVec.ofNat 8 34) = 58) :
    countEncoderDelimWhitespace m colon comma multi leading indent =
      1 + (if colon then 1 else 0) := by
  simp [countEncoderDelimWhitespace, h]

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L651-L663
def appendEncoderIndent (out leading indent : List Nat) (n : Int) : List Nat :=
  if n = 0 then out
  else out ++ [10] ++ leading ++ (List.replicate (n - 1).toNat indent).flatten

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L634-L649
def appendEncoderWhitespace (m : Machine) (next : BitVec 8)
    (colonSpace commaSpace multiline : Bool) (out leading indent : List Nat) : List Nat :=
  let delim := needDelim m next
  if delim == 58 then
    if colonSpace then out ++ [32] else out
  else
    let out := if delim == 44 && commaSpace then out ++ [32] else out
    if multiline then appendEncoderIndent out leading indent (Int.ofNat (needIndent m next))
    else out

theorem appendEncoderIndent_zero (out leading indent : List Nat) :
    appendEncoderIndent out leading indent 0 = out := rfl

theorem appendEncoderWhitespace_colon (m : Machine) (next : BitVec 8)
    (colon comma multi : Bool) (out leading indent : List Nat)
    (h : needDelim m next = 58) :
    appendEncoderWhitespace m next colon comma multi out leading indent =
      (if colon then out ++ [32] else out) := by
  simp [appendEncoderWhitespace, h]

end GoLean.Encoding.Json
