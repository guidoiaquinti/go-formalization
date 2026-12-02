import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalErrorAfter
import GoLean.Encoding.Json.UnmarshalErrorAfterSkipping
import GoLean.Encoding.Json.JsontextReadToken

open GoLean.Encoding.Json

private def scan (input : List Nat) (depth : Nat) (offset : Nat)
    (state : TokenStack.Machine) : Nat → Nat × Option String
  | 0 => (offset, some "syntax")
  | fuel + 1 =>
    if TokenStack.depth state < depth then (offset, none)
    else match readJsontextToken input offset state with
      | .error _ => (offset, some "syntax")
      | .ok (_, next, stack) => scan input depth next stack fuel

def main : IO Unit := runTuple fun row => do
  let legacy :: count :: bytes := row | throw (IO.userError "expected legacy flag and token count")
  let input := bytes.map Int.toNat
  let (kind, offset, stack) ← (List.range count.toNat).foldlM
    (fun (_, offset, stack) _ =>
      match readJsontextToken input offset stack with
      | .ok token => pure token
      | .error err => throw (IO.userError err))
    (0, 0, ({} : TokenStack.Machine))
  let previous := if kind == 91 then [91] else [116, 114, 117, 101]
  let before := newUnmarshalErrorAfter ⟨stack, {}, {}⟩ offset previous
    (legacy == 1) .directEOF
  let (depth, length) := TokenStack.depthLength stack
  let (result, next) := newUnmarshalErrorAfterWithSkipping (legacy == 1) before offset
    (fun current =>
      if depth > 1 && length == 0 then scan input depth current stack (input.length + 1)
      else (current, none))
  return match result with
    | .error err => s!"{err}|{next}"
    | .ok (pos, pointer, gotKind, cause) =>
      let label := if cause == .unexpectedEOF then "unexpected" else "other"
      s!"{pos}|{String.ofList ((pointer.getD []).map Char.ofNat)}|{gotKind}|{label}|{next}"
