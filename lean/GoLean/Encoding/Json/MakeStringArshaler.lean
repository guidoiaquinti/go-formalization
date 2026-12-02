import GoLean.Encoding.Json.MakeBoolArshaler
import GoLean.Encoding.Json.Wire.StringRead

namespace GoLean.Encoding.Json

inductive StringArshalerInput where
  | null
  | string (bytes : List Nat)
  | other

/-- Go 1.27.0 arshal_default.go:211–305. The outer decoder has already
read the token and unquoted any string. Inputs and initial values are
valid UTF-8. Quoting uses compact output with default escaping. -/
def makeStringArshaler (options : BoolArshalerOptions) (initial : List Nat)
    (input : StringArshalerInput) : Except String (List Nat) × (List Nat × String) :=
  if options.stringTag && !(options.legacyString || options.legacyErrors) then
    (.error "tag", initial, "tag")
  else if options.formatTag then (.error "format", initial, "format")
  else
    let stringify := options.stringTag && options.legacyString
    let quote := fun bytes => (Wire.QuotedText.appendQuote [] bytes false false false).1
    let token := quote initial
    let nullValue := if options.legacyMerge then initial else []
    let decoded := match input with
      | .null => (nullValue, "ok")
      | .other => (initial, "type")
      | .string bytes =>
        if !stringify then (bytes, "ok")
        else
          let (value, issue) := Wire.StringRead.textAppendUnquote [] bytes
          if issue != .ok then (initial, "syntax")
          else if value == [110, 117, 108, 108] then (nullValue, "ok")
          else (value, "ok")
    (.ok (if stringify then quote token else token), decoded)

theorem makeStringArshaler_tagPrecedesFormat (initial : List Nat) (input : StringArshalerInput) :
    makeStringArshaler ⟨true, false, false, true, false⟩ initial input =
      (.error "tag", initial, "tag") := rfl

theorem makeStringArshaler_nullMerge (initial : List Nat) :
    (makeStringArshaler ⟨false, false, false, false, true⟩ initial .null).2 =
      (initial, "ok") := rfl

end GoLean.Encoding.Json
