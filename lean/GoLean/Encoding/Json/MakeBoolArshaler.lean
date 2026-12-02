namespace GoLean.Encoding.Json

structure BoolArshalerOptions where
  stringTag : Bool
  legacyString : Bool
  legacyErrors : Bool
  formatTag : Bool
  legacyMerge : Bool

inductive BoolInput where
  | null
  | boolean (value : Bool)
  | string (value : String)
  | other

/-- Go 1.27.0 encoding/json/v2/arshal_default.go:126–209.
The model uses normalized tokens and separates output bytes from writer state. -/
def makeBoolArshaler (options : BoolArshalerOptions) (initial : Bool) (input : BoolInput) :
    Except String String × (Bool × String) :=
  if options.stringTag && !(options.legacyString || options.legacyErrors) then
    (.error "tag", initial, "tag")
  else if options.formatTag then (.error "format", initial, "format")
  else
    let stringify := options.stringTag && options.legacyString
    let literal := if initial then "true" else "false"
    let output := if stringify then "\"" ++ literal ++ "\"" else literal
    let nullValue := if options.legacyMerge then initial else false
    let decoded := match input with
      | .null => (nullValue, "ok")
      | .boolean b => if stringify then (initial, "type") else (b, "ok")
      | .string s =>
        if !stringify then (initial, "type")
        else if s == "true" then (true, "ok")
        else if s == "false" then (false, "ok")
        else if s == "null" then (nullValue, "ok")
        else (initial, "syntax")
      | .other => (initial, "type")
    (.ok output, decoded)

theorem makeBoolArshaler_nullMerge (initial : Bool) :
    (makeBoolArshaler ⟨false, false, false, false, true⟩ initial .null).2 =
      (initial, "ok") := rfl

theorem makeBoolArshaler_invalidTagPrecedesFormat (initial : Bool) (input : BoolInput) :
    makeBoolArshaler ⟨true, false, false, true, false⟩ initial input =
      (.error "tag", initial, "tag") := rfl

end GoLean.Encoding.Json
