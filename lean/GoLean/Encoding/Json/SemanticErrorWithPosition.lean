import GoLean.Encoding.Json.ErrorClasses
import GoLean.Encoding.Json.StackPointer

namespace GoLean.Encoding.Json

structure SemanticPosition where
  action : String := ""
  goType : String := ""
  offset : Nat := 0
  pointer : List Nat := []

/-- Go 1.27.0 encoding/json/v2/errors.go:219–262.
Coder observers supply the offset, delimiter width and previous raw size.
Name storage in the supplied token stack has already been copied. -/
def newSemanticErrorWithPosition (encoder : Bool) (state : StackPointer.State)
    (previous : Nat × Nat) (offset delim previousSize : Nat)
    (goType : String) (diagnostic : SemanticPosition) (cause : ErrorClasses.ErrorKind) :
    SemanticPosition × ErrorClasses.ErrorKind :=
  let current := TokenStack.depthLength state.machine
  let next := previous == current
  let candidate := if encoder || next || previousSize == 0 then offset + delim
    else offset - previousSize
  let whereAt : Int := if next then 1
    else if previous.1 == current.1 && previous.2 + 1 == current.2 then -1 else 0
  let result := {
    action := if diagnostic.action.isEmpty then (if encoder then "marshal" else "unmarshal")
      else diagnostic.action
    goType := if diagnostic.goType.isEmpty then goType else diagnostic.goType
    offset := if diagnostic.offset == 0 then candidate else diagnostic.offset
    pointer := if diagnostic.pointer.isEmpty then
      (StackPointer.appendStackPointer state [] whereAt).getD [] else diagnostic.pointer
  }
  (result, ErrorClasses.toUnexpectedEOF cause)

theorem newSemanticErrorWithPosition_keepsOffset
    (encoder : Bool) (state : StackPointer.State) (previous : Nat × Nat)
    (offset delim previousSize : Nat) (goType : String)
    (diagnostic : SemanticPosition) (cause : ErrorClasses.ErrorKind)
    (populated : diagnostic.offset ≠ 0) :
    (newSemanticErrorWithPosition encoder state previous offset delim previousSize
      goType diagnostic cause).1.offset = diagnostic.offset := by
  simp [newSemanticErrorWithPosition, populated]

end GoLean.Encoding.Json
