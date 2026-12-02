import GoLean.Encoding.Json.DecoderDelimWhitespace
import GoLean.Encoding.Json.ErrorClasses
import GoLean.Encoding.Json.StackPointer

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/errors.go:138–149.
The unread suffix follows peeking. Name storage has already been copied. -/
def newUnmarshalErrorBefore (state : StackPointer.State) (offset : Nat)
    (unread : List Nat) (legacy : Bool) (peekKind : Nat) (cause : ErrorClasses.ErrorKind) :
    Nat × Option (List Nat) × Nat × ErrorClasses.ErrorKind :=
  (offset + countNextDelimWhitespace unread, StackPointer.appendStackPointer state [] 1,
    if legacy then peekKind else 0, ErrorClasses.toUnexpectedEOF cause)

theorem newUnmarshalErrorBefore_kind (state : StackPointer.State) (offset kind : Nat)
    (unread : List Nat) (cause : ErrorClasses.ErrorKind) :
    (newUnmarshalErrorBefore state offset unread true kind cause).2.2.1 = kind ∧
    (newUnmarshalErrorBefore state offset unread false kind cause).2.2.1 = 0 := ⟨rfl, rfl⟩

end GoLean.Encoding.Json
