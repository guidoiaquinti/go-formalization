import GoLean.Encoding.Json.ErrorClasses
import GoLean.Encoding.Json.StackPointer
import GoLean.Encoding.Json.ValueTokens

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/errors.go:164–180. The previous token or
value is supplied and the name stack has already been copied. -/
def newUnmarshalErrorAfter (state : StackPointer.State) (offset : Nat)
    (previous : List Nat) (legacy : Bool) (cause : ErrorClasses.ErrorKind) :
    Nat × Option (List Nat) × Nat × ErrorClasses.ErrorKind :=
  let kind := ValueTokens.valueKind ⟨some previous, previous.length⟩
  let start := offset - previous.length
  let position := if legacy then
    start + (if kind == 91 || kind == 123 then 1 else previous.length)
    else start
  (position, StackPointer.appendStackPointer state [] (-1), kind,
    ErrorClasses.toUnexpectedEOF cause)

theorem newUnmarshalErrorAfter_modernOffset (state : StackPointer.State)
    (endOffset : Nat) (previous : List Nat) (cause : ErrorClasses.ErrorKind) :
    (newUnmarshalErrorAfter state endOffset previous false cause).1 =
      endOffset - previous.length := rfl

theorem newUnmarshalErrorAfter_legacyArrayOffset (state : StackPointer.State)
    (endOffset : Nat) (tail : List Nat) (cause : ErrorClasses.ErrorKind) :
    (newUnmarshalErrorAfter state endOffset (91 :: tail) true cause).1 =
      endOffset - (91 :: tail).length + 1 := rfl

end GoLean.Encoding.Json
