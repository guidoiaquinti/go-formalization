import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalErrorBefore

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let count :: offset :: legacy :: kind :: code :: unread := row
    | throw (IO.userError "expected decoder state and unread bytes")
  let stack : TokenStack.Machine :=
    if count < 0 then {} else
      (List.range count.toNat).foldl (fun s _ => (TokenStack.appendLiteral s).2)
        (TokenStack.pushArray {}).2
  let cause : ErrorClasses.ErrorKind :=
    if code == 0 then .nilError
    else if code == 1 then .directEOF
    else if code == 2 then .wrappedEOF else .ordinary
  let (position, pointer, gotKind, status) := newUnmarshalErrorBefore ⟨stack, {}, {}⟩
    offset.toNat (unread.map Int.toNat) (legacy == 1) kind.toNat cause
  let name := match status with
    | .nilError => "nil"
    | .unexpectedEOF => "unexpected"
    | .wrappedEOF => "wrapped"
    | _ => "ordinary"
  return s!"{position}|{String.ofList ((pointer.getD []).map Char.ofNat)}|{gotKind}|{name}"
