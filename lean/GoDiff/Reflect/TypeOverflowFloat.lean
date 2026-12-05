import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeOverflowFloat

open GoLean.Reflect.TypeOverflowFloat

def main : IO Unit := runTuple fun row => do
  let (descriptor, input) ← match row with
    | [1, 32, bits] => pure (Descriptor.float32, bits)
    | [1, 64, bits] => pure (Descriptor.float64, bits)
    | 0 :: bits :: points =>
      pure (Descriptor.other (String.ofList (points.map fun point => Char.ofNat point.toNat)), bits)
    | _ => throw (IO.userError "missing overflow profile")
  return match typeOverflowFloat descriptor (BitVec.ofNat 64 input.toNat) with
  | .ok result => toString result
  | .error msg => "!" ++ msg
