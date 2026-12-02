import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalErrorBefore
import GoLean.Encoding.Json.UnmarshalErrorBeforeSkipping

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let count :: offset :: legacy :: kind :: size :: malformed :: unread := row
    | throw (IO.userError "expected decoder state and unread bytes")
  let stack : TokenStack.Machine :=
    if count < 0 then {} else (TokenStack.appendLiteral (TokenStack.pushArray {}).2).2
  let input := unread.map Int.toNat
  let before := newUnmarshalErrorBefore ⟨stack, {}, {}⟩ offset.toNat input
    (legacy == 1) kind.toNat .directEOF
  let (result, next) := newUnmarshalErrorBeforeWithSkipping (legacy == 1) before offset.toNat
    (fun current =>
      if malformed == 1 then (current, some "syntax")
      else (current + countNextDelimWhitespace input + size.toNat, none))
  return match result with
    | .error err => s!"{err}|{next}"
    | .ok (pos, pointer, gotKind, cause) =>
      let label := if cause == .unexpectedEOF then "unexpected" else "other"
      s!"{pos}|{String.ofList ((pointer.getD []).map Char.ofNat)}|{gotKind}|{label}|{next}"
