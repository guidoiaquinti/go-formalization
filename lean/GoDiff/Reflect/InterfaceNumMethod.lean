import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.InterfaceNumMethod

open GoLean.Reflect.InterfaceNumMethod

def main : IO Unit := runTuple fun row => do
  let [present, exported, hidden] := row |
    throw (IO.userError "expected receiver presence, exported and hidden method counts")
  let methods := List.replicate exported.toNat true ++ List.replicate hidden.toNat false
  return match interfaceNumMethod (if present == 0 then none else some methods) with
  | .error () => "nil receiver panic"
  | .ok count => toString count
