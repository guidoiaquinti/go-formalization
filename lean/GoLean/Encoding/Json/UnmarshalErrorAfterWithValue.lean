import GoLean.Encoding.Json.UnmarshalErrorAfter

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/errors.go:184–190.
Lean byte lists are immutable, so the copied value is modeled by its bytes. -/
def newUnmarshalErrorAfterWithValue (state : StackPointer.State) (offset : Nat)
    (previous : List Nat) (legacy : Bool) (cause : ErrorClasses.ErrorKind) :
    (Nat × Option (List Nat) × Nat × ErrorClasses.ErrorKind) × Option (List Nat) :=
  let diagnostic := newUnmarshalErrorAfter state offset previous legacy cause
  let kind := diagnostic.2.2.1
  let value := if kind == 34 || kind == 48 then
    ValueTokens.valueClone ⟨some previous, previous.length⟩
    else none
  (diagnostic, value)

theorem newUnmarshalErrorAfterWithValue_keepsDiagnostic (state : StackPointer.State)
    (offset : Nat) (previous : List Nat) (legacy : Bool) (cause : ErrorClasses.ErrorKind) :
    (newUnmarshalErrorAfterWithValue state offset previous legacy cause).1 =
      newUnmarshalErrorAfter state offset previous legacy cause := rfl

theorem newUnmarshalErrorAfterWithValue_number (state : StackPointer.State)
    (offset : Nat) (legacy : Bool) (cause : ErrorClasses.ErrorKind) :
    (newUnmarshalErrorAfterWithValue state offset [45, 49, 50, 46, 53] legacy cause).2 =
      some [45, 49, 50, 46, 53] := rfl

end GoLean.Encoding.Json
