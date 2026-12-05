import GoDiff.Math.Bits.Tuple
import GoLean.Net.Http.TraceCompose

open GoLean.Net.Http.Trace

private def callback (id : Nat) (kind result : Int) : Option Callback :=
  if kind = 0 then none else some ⟨id, result, kind = 2⟩

def main : IO Unit := runTuple fun row => do
  let [op, first, second, firstResult, secondResult, returns] := row
    | throw (IO.userError "expected composition profile")
  let a := callback 1 first firstResult
  let b := callback 2 second secondResult
  let hooks := match op with
    | 0 => compose0to0 a b
    | 1 => compose1to0 a b
    | 2 => compose2to0 a b
    | 3 => compose2to1 a b
    | 4 => compose3to0 a b
    | _ => (composeTrace [a] (if op = 6 then none else some [b])).headD []
  if hooks.isEmpty then return "nil"
  let result := invoke (returns != 0) hooks
  let calls := String.intercalate "," (result.calls.map toString)
  return s!"{calls}:{result.panicked}:{result.result.elim "-" toString}"
