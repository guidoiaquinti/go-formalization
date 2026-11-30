import GoLean.Encoding.Json.Pointer
import GoLean.Encoding.Json.Wire.StringRead

namespace GoLean.Encoding.Json

/-- Models a valid quoted JSON name and reports whether the wrapper is reused.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/errors.go#L181-L191 -/
def wrapWithObjectName (suffix : Option (List Nat)) (quoted : List Nat) : Bool × List Nat :=
  let name := (Wire.StringRead.unquoteMayCopy quoted false).1
  (suffix.isSome, Pointer.appendToken (suffix.getD []) name)

theorem wrapWithObjectName_retainsWrapper (suffix quoted : List Nat) :
    (wrapWithObjectName (some suffix) quoted).1 = true := rfl

theorem wrapWithObjectName_escapesSlashAndTilde :
    wrapWithObjectName none [34, 47, 126, 34] =
      (false, [47, 126, 49, 126, 48]) := rfl

end GoLean.Encoding.Json
