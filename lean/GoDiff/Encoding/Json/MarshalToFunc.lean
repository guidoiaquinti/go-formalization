import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MarshalToFunc

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [legacy, emission, result] := row
    | throw (IO.userError "expected three MarshalToFunc fields")
  let after : Nat × Nat :=
    if emission == 0 then (0, 0)
    else if emission == 1 then (0, 1)
    else (1, 0)
  let err := if result == 1 then some "unsupported"
    else if result == 2 then some "callback" else none
  return marshalToFunc (legacy == 1) (0, 0) after err
