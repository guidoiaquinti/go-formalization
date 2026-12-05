import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeOverflowInt

open GoLean.Reflect.TypeOverflowInt

def main : IO Unit := runTuple fun row => do
  let (descriptor, input) ← match row with
    | [1, width, value] =>
      let w : Option Width := match width with
        | 8 => some .bits8
        | 16 => some .bits16
        | 32 => some .bits32
        | 64 => some .bits64
        | _ => none
      let some w := w | throw (IO.userError "unsupported signed width")
      pure (Descriptor.signed w, value)
    | 0 :: value :: points =>
      pure (Descriptor.other (String.ofList (points.map fun point => Char.ofNat point.toNat)), value)
    | _ => throw (IO.userError "missing overflow profile")
  return match typeOverflowInt descriptor (BitVec.ofInt 64 input) with
  | .ok result => toString result
  | .error msg => "!" ++ msg
