import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeLen

open GoLean.Reflect.TypeLen

def main : IO Unit := runTuple fun row => do
  let descriptor ← match row with
    | [1, length, elementBytes] => pure (.array length.toNat elementBytes.toNat)
    | 0 :: points =>
      pure (.other (String.ofList (points.map fun point => Char.ofNat point.toNat)))
    | _ => throw (IO.userError "expected array metadata or a rejected type name")
  return match typeLen descriptor with
    | .error msg => "!" ++ msg
    | .ok length => toString length
