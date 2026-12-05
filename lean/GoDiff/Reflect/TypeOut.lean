import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeOut

open GoLean.Reflect.TypeOut

def main : IO Unit := runTuple fun row => do
  let result ← match row with
    | 1 :: index :: descriptors => pure (typeOut (.function (descriptors.map Int.toNat)) index)
    | 0 :: index :: points =>
      pure (typeOut (.other (String.ofList (points.map fun point => Char.ofNat point.toNat))) index)
    | _ => throw (IO.userError "expected result descriptors or rejected type name")
  return match result with
    | .error msg => "!" ++ msg
    | .ok descriptor => toString descriptor
