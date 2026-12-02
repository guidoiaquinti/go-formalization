import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalErrorAfterWithValue

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let array :: offset :: legacy :: code :: previous := row
    | throw (IO.userError "expected decoder state and previous value")
  let stack : TokenStack.Machine :=
    if array == 0 then {} else
      (TokenStack.appendLiteral (TokenStack.appendLiteral (TokenStack.pushArray {}).2).2).2
  let cause : ErrorClasses.ErrorKind := if code == 0 then .directEOF else .wrappedEOF
  let ((position, pointer, gotKind, status), value) := newUnmarshalErrorAfterWithValue ⟨stack, {}, {}⟩
    offset.toNat (previous.map Int.toNat) (legacy == 1) cause
  let name := if status == .unexpectedEOF then "unexpected" else "wrapped"
  return s!"{position}|{String.ofList ((pointer.getD []).map Char.ofNat)}|{gotKind}|{name}|{String.ofList ((value.getD []).map Char.ofNat)}"
