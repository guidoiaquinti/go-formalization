import GoLean.Encoding.Json.EncoderDelimWhitespace
import GoLean.Encoding.Json.Wire.Lexical
import GoLean.Encoding.Json.Wire.QuotedText

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/jsontext/encode.go:443–509.
Models string and number array elements, excluding flushing and name namespaces.
The callback appends bytes or returns an error without overwriting its prefix. -/
def encoderAppendRaw (stringKind safeASCII commaSpace : Bool) (out : List Nat)
    (stack : TokenStack.Machine) (callback : List Nat → Except String (List Nat)) :
    Except String (List Nat × TokenStack.Machine) := do
  let kind : BitVec 8 := if stringKind then 34 else 48
  let staged := TokenStack.mayAppendDelim stack out kind
  let staged := appendEncoderWhitespace stack kind false commaSpace false staged [] []
  let raw ← callback (if stringKind then staged ++ [34] else staged)
  let formatted ← if stringKind then do
    let body := raw.drop (staged.length + 1)
    if safeASCII || !Wire.needEscape body then pure (raw ++ [34])
    else
      let (quoted, invalid) := Wire.QuotedText.appendQuote staged body false false false
      if invalid then throw "syntax" else pure quoted
    else pure raw
  let (status, next) := if stringKind then TokenStack.appendString stack
    else TokenStack.appendNumber stack
  if status != .ok then throw "syntax"
  return (formatted, next)

theorem encoderAppendRaw_callbackError (stringKind safeASCII commaSpace : Bool)
    (out : List Nat) (stack : TokenStack.Machine) (err : String) :
    encoderAppendRaw stringKind safeASCII commaSpace out stack (fun _ => .error err) =
      .error err := rfl

end GoLean.Encoding.Json
