namespace GoLean.Encoding.Json

inductive FloatArshalerValue where
  | finite (decimal : String)
  | nan | positiveInfinity | negativeInfinity

inductive FloatArshalerInput where
  | null
  | number (value : FloatArshalerValue) (rangeError : Bool)
  | string (text : String) (validJSONNumber : Bool) (parsed : Option (FloatArshalerValue × Bool))
  | other

inductive FloatArshalerFormat where
  | default | nonfinite | invalid

def FloatArshalerValue.display : FloatArshalerValue → String
  | .finite text => text
  | .nan => "NaN"
  | .positiveInfinity => "+Inf"
  | .negativeInfinity => "-Inf"

private def nonfiniteValue : String → Option FloatArshalerValue
  | "NaN" => some .nan
  | "Infinity" => some .positiveInfinity
  | "-Infinity" => some .negativeInfinity
  | _ => none

/-- Go 1.27.0 arshal_default.go:656–772. Compact root formatting.
Decimal conversion, JSON number validation and outer token parsing are supplied. -/
def makeFloatArshaler (format : FloatArshalerFormat) (stringify legacy merge : Bool)
    (initial : FloatArshalerValue) (input : FloatArshalerInput) :
    Except String String × (FloatArshalerValue × String) :=
  match format with
  | .invalid => (.error "format", initial, "format")
  | .default | .nonfinite =>
    let allowNonfinite := match format with | .nonfinite => true | _ => false
    let quote := fun text => "\"" ++ text ++ "\""
    let output : Except String String := match initial with
      | .finite text => .ok (if stringify then quote text else text)
      | .nan => if allowNonfinite then .ok (quote "NaN") else .error "nonfinite"
      | .positiveInfinity => if allowNonfinite then .ok (quote "Infinity") else .error "nonfinite"
      | .negativeInfinity => if allowNonfinite then .ok (quote "-Infinity") else .error "nonfinite"
    let nullValue := if merge then initial else .finite "0"
    let convert := fun value outOfRange =>
      if outOfRange then (value, "range") else (value, "ok")
    let decoded := match input with
      | .null => (nullValue, "ok")
      | .other => (initial, "type")
      | .number value outOfRange =>
        if stringify then (initial, "type") else convert value outOfRange
      | .string text valid parsed =>
        match if allowNonfinite then nonfiniteValue text else none with
        | some value => (value, "ok")
        | none =>
          if !stringify then (initial, "type")
          else if legacy then
            match parsed with
            | some (value, false) => (value, "ok")
            | some (_, true) => (initial, "range")
            | none => if text == "null" then (nullValue, "ok") else (initial, "syntax")
          else if !valid then (initial, "syntax")
          else match parsed with
            | some (value, outOfRange) => convert value outOfRange
            | none => (initial, "syntax")
    (output, decoded)

theorem makeFloatArshaler_rangeCommit (initial overflow : FloatArshalerValue) (merge : Bool) :
    (makeFloatArshaler .default false false merge initial (.number overflow true)).2 =
      (overflow, "range") := rfl

theorem makeFloatArshaler_legacyRangePreserves (initial overflow : FloatArshalerValue)
    (merge : Bool) (text : String) :
    (makeFloatArshaler .default true true merge initial
      (.string text true (some (overflow, true)))).2 = (initial, "range") := rfl

end GoLean.Encoding.Json
