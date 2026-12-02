namespace GoLean.Encoding.Json

structure StructMarshalMember where
  name : String
  token : String
  goZero : Bool
  legacyEmpty : Bool
  jsonEmpty : Bool
  omitZero : Bool
  omitEmpty : Bool

private def keepStructMember (globalZero legacy : Bool) (field : StructMarshalMember) : Bool :=
  !((field.omitZero || globalZero) && field.goZero) &&
    !(field.omitEmpty && (if legacy then field.legacyEmpty else field.jsonEmpty))

private def appendStructFallback (allowDuplicates : Bool) (seen : List String)
    (members : List (String × String)) : List (String × String) → List (String × String) × Bool
  | [] => (members.reverse, false)
  | (name, token) :: rest =>
    if !allowDuplicates && seen.contains name then (members.reverse, true)
    else appendStructFallback allowDuplicates (name :: seen) ((name, token) :: members) rest

/-- Marshal path in Go 1.27.0 arshal_default.go:1116–1280.
Field zero predicates and JSON tokens are supplied. Fallback members have
already been ordered and carry exact name matches. Writes succeed. -/
def makeStructArshaler (globalZero legacy allowDuplicates : Bool)
    (fields : List StructMarshalMember) (fallback : List (String × String)) :
    List (String × String) × Bool :=
  let written := (fields.filter (keepStructMember globalZero legacy)).map fun f => (f.name, f.token)
  appendStructFallback allowDuplicates (written.map Prod.fst) written.reverse fallback

theorem makeStructArshaler_zeroNotJSONEmpty :
    makeStructArshaler false false false [⟨"n", "0", true, true, false, false, true⟩] [] =
      ([("n", "0")], false) := rfl

theorem makeStructArshaler_omittedNameAvailable (token : String) :
    makeStructArshaler false true false [⟨"n", "0", true, true, false, false, true⟩]
      [("n", token)] = ([("n", token)], false) := rfl

end GoLean.Encoding.Json
