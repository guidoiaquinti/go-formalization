import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeOverflowComplex

open GoLean.Reflect.TypeOverflowComplex

def main : IO Unit := runTuple fun row => do
  let (descriptor, real, imag) ← match row with
    | [1, 64, real, imag] => pure (Descriptor.complex64, real, imag)
    | [1, 128, real, imag] => pure (Descriptor.complex128, real, imag)
    | 0 :: real :: imag :: points =>
      pure (Descriptor.other (String.ofList (points.map fun point => Char.ofNat point.toNat)), real, imag)
    | _ => throw (IO.userError "missing overflow profile")
  return match typeOverflowComplex descriptor (BitVec.ofNat 64 real.toNat) (BitVec.ofNat 64 imag.toNat) with
  | .ok result => toString result
  | .error msg => "!" ++ msg
