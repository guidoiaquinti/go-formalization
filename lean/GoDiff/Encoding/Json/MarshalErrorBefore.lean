import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MarshalErrorBefore

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [count, offset, comma, multiline, code] := row
    | throw (IO.userError "expected five marshal error fields")
  let stack : TokenStack.Machine :=
    if count < 0 then {} else
      (List.range count.toNat).foldl (fun s _ => (TokenStack.appendLiteral s).2)
        (TokenStack.pushArray {}).2
  let cause : ErrorClasses.ErrorKind :=
    if code == 0 then .nilError
    else if code == 1 then .directEOF
    else if code == 2 then .wrappedEOF else .ordinary
  let (position, pointer, status) := newMarshalErrorBefore ⟨stack, {}, {}⟩ offset.toNat
    (comma == 1) false (multiline == 1) 1 2 cause
  let name := match status with
    | .nilError => "nil"
    | .unexpectedEOF => "unexpected"
    | .wrappedEOF => "wrapped"
    | _ => "ordinary"
  return s!"{position}|{String.ofList ((pointer.getD []).map Char.ofNat)}|{name}"
