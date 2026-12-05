import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueMethodsIter

open GoLean.Reflect.ValueMethodsIter

private def fixture (shape state : Int) : IO Receiver := do
  match shape with
  | 0 => pure .invalid
  | 1 => pure (.nilInterface false)
  | 2 => pure (.nilInterface true)
  | 3 => pure (.ready state [])
  | 4 | 6 | 7 => pure (.ready state [.alpha, .zulu])
  | 5 => pure (.ready state [.alpha, .middle, .zulu])
  | _ => throw (IO.userError "unknown method receiver")

def main : IO Unit := runTuple fun row => do
  let [shape, state, argument, budget] := row |
    throw (IO.userError "expected receiver, state, argument and callback budget")
  let receiver ← fixture shape state
  return match valueMethods receiver budget.toNat argument with
    | .error msg => "eager!" ++ msg
    | .ok (.error msg) => "iterate!" ++ msg
    | .ok (.ok (events, final)) =>
      s!"|{final}|" ++ String.intercalate "," (events.map fun (name, result) => s!"{name}:{result}")
