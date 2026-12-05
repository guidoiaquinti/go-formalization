import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeNumField

open GoLean.Reflect.TypeNumField

def main : IO Unit := runTuple fun row => do
  let descriptor ← match row with
    | 0 :: points =>
      pure (.other (String.ofList (points.map fun point => Char.ofNat point.toNat)))
    | 1 :: tokens =>
      pure (.struct (tokens.map fun token => if token == 0 then .ordinary else .embedded (token.toNat - 1)))
    | _ => throw (IO.userError "expected struct metadata or rejected type name")
  return match typeNumField descriptor with
    | .error msg => "!" ++ msg
    | .ok count => toString count
