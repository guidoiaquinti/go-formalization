import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalFromFunc

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [legacy, consumption, result] := row
    | throw (IO.userError "expected three UnmarshalFromFunc fields")
  let after : Nat × Nat :=
    if consumption == 1 then (1, 1)
    else if consumption == 2 then (2, 0)
    else (1, 0)
  let err := if result == 1 then some "unsupported"
    else if result == 2 then some "callback" else none
  return unmarshalFromFunc (legacy == 1) (consumption == 3) (1, 0) after err
    (fun _ => none)
