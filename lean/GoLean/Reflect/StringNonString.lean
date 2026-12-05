namespace GoLean.Reflect.StringNonString

/-- Go 1.27.0, src/reflect/value.go:2462–2469. The helper is
given the result of Type.String only for a valid Value. The concrete
payload is not queried, including a direct call with a String kind. -/
def stringNonString : Option String → String
  | none => "<invalid Value>"
  | some descriptor => "<" ++ descriptor ++ " Value>"

theorem stringNonString_invalid :
    stringNonString none = "<invalid Value>" := rfl

theorem stringNonString_descriptor (descriptor : String) :
    stringNonString (some descriptor) = "<" ++ descriptor ++ " Value>" := rfl

theorem stringNonString_string :
    stringNonString (some "string") = "<string Value>" := rfl

end GoLean.Reflect.StringNonString
