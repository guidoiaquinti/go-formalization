import GoLean.Net.Url.ErrorMethods
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Encoding.Json

abbrev LegacyBytes := List Nat

private def ascii (s : String) : LegacyBytes := s.toList.map Char.toNat

/-- Go 1.27.0 src/encoding/json/v2_decode.go:197. -/
def numberString (n : LegacyBytes) : LegacyBytes := n

/-- Go 1.27.0 src/encoding/json/v2_stream.go:205–207. The input is a rune. -/
def delimString (delim : BitVec 32) : LegacyBytes :=
  GoLean.Unicode.Utf8.appendRune [] delim.toInt

/-- Go 1.27.0 src/encoding/json/v2_encode.go:239–241.
    A missing result denotes a nil receiver panic. -/
def invalidUTF8Error (value : Option LegacyBytes) : Option LegacyBytes :=
  value.map fun text => ascii "json: invalid UTF-8 in string: " ++ GoLean.Net.Url.quoteGoString text

structure LegacyFieldError where
  key : LegacyBytes
  field : LegacyBytes
  typeName : Option LegacyBytes

/-- Go 1.27.0 src/encoding/json/v2_decode.go:172–174. A missing
    receiver or reflect.Type interface panics. -/
def unmarshalFieldError (value : Option LegacyFieldError) : Option LegacyBytes := do
  let e ← value
  let typ ← e.typeName
  return ascii "json: cannot unmarshal object key " ++ GoLean.Net.Url.quoteGoString e.key ++
    ascii " into unexported field " ++ e.field ++ ascii " of type " ++ typ

theorem numberString_preserves (n : LegacyBytes) : numberString n = n := rfl

theorem delimString_invalid :
    delimString (0xffffffff : BitVec 32) = [239, 191, 189] := rfl

theorem invalidUTF8Error_nil : invalidUTF8Error none = none := rfl

theorem unmarshalFieldError_missingType (key field : LegacyBytes) :
    unmarshalFieldError (some ⟨key, field, none⟩) = none := rfl

end GoLean.Encoding.Json
