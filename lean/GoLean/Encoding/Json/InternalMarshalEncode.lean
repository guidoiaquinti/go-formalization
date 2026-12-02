namespace GoLean.Encoding.Json

inductive MarshalArgument where
  | nilValue
  | value
  | pointer

inductive MarshalCallbackResult where
  | decline
  | handled (updated : Int) (result : Except String String)

/-- Go 1.27.0 encoding/json/v2/arshal.go:227–251.
Models addressability for a scalar and the selected lookup result.
Output and callback errors are supplied, with encoder state projected away. -/
def internalMarshalEncode (argument : MarshalArgument) (original : Int)
    (fallback : Int → Except String String) (callback : Option (Int → MarshalCallbackResult)) :
    Int × Bool × Except String String :=
  match argument with
  | .nilValue => (original, false, .ok "null")
  | .value | .pointer =>
    match callback with
    | none => (original, false, fallback original)
    | some run =>
      match run original with
      | .decline => (original, true, fallback original)
      | .handled updated output =>
        (match argument with | .pointer => updated | _ => original, true, output)

theorem internalMarshalEncode_nil (original : Int) (fallback : Int → Except String String)
    (callback : Option (Int → MarshalCallbackResult)) :
    internalMarshalEncode .nilValue original fallback callback =
      (original, false, .ok "null") := rfl

theorem internalMarshalEncode_pointerFailure (original updated : Int)
    (fallback : Int → Except String String) (err : String) :
    internalMarshalEncode .pointer original fallback (some fun _ => .handled updated (.error err)) =
      (updated, true, .error err) := rfl

end GoLean.Encoding.Json
