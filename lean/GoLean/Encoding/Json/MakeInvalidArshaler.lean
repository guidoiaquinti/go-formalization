namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/arshal_default.go:1970–1992.
The input observation supplies the kind and committed offset resulting
from ReadValue, or the resulting read error and offset. -/
def makeInvalidArshaler (legacy : Bool) (start : Nat)
    (read : Except String Nat × Nat) : String × String × Nat :=
  let (decode, offset) :=
    if !legacy then ("before", start)
    else match read with
      | (.error cause, offset) => (cause, offset)
      | (.ok kind, offset) => (if kind == 110 then "ok" else "after", offset)
  ("before", decode, offset)

theorem makeInvalidArshaler_modern (start : Nat) (read : Except String Nat × Nat) :
    makeInvalidArshaler false start read = ("before", "before", start) := rfl

theorem makeInvalidArshaler_legacyNull (start stop : Nat) :
    makeInvalidArshaler true start (.ok 110, stop) = ("before", "ok", stop) := rfl

end GoLean.Encoding.Json
