namespace GoLean.Encoding.Json

inductive AnyMarshalInput where
  | null
  | boolean (value : Bool)
  | string (encoded : String)
  | float (encoded : Option String)
  | object | array | other

/-- Go 1.27.0 encoding/json/v2/arshal_any.go:32–59. String and finite
float bytes, container formatting, and reflective encoding are supplied. -/
def marshalValueAny (input : AnyMarshalInput)
    (object array : Except String String) (fallback : Bool × Except String String) :
    Bool × Except String String :=
  match input with
  | .null => (false, .ok "null")
  | .boolean b => (false, .ok (if b then "true" else "false"))
  | .string encoded | .float (some encoded) => (false, .ok encoded)
  | .object => (false, object)
  | .array => (false, array)
  | .float none | .other => fallback

theorem marshalValueAny_finite (value : String) (object array : Except String String)
    (fallback : Bool × Except String String) :
    marshalValueAny (.float (some value)) object array fallback = (false, .ok value) := rfl

theorem marshalValueAny_nonfinite (object array : Except String String)
    (fallback : Bool × Except String String) :
    marshalValueAny (.float none) object array fallback = fallback := rfl

end GoLean.Encoding.Json
