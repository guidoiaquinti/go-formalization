import GoDiff.Math.Bits.Tuple
import GoLean.Errors.Join

open GoLean.Errors

def main : IO Unit := runTuple fun row => do
  let slots ← match row with
    | 1 :: ids => pure (ids.map fun id => if id == 0 then none else some id.toNat)
    | _ => throw (IO.userError "expected join tag followed by error identities")
  return match joinErrors slots with
  | none => "nil"
  | some (capacity, ids) => s!"join {capacity}" ++ String.join (ids.map fun id => s!" {id}")
