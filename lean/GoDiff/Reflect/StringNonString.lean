import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.StringNonString

open GoLean.Reflect.StringNonString

def main : IO Unit := runTuple fun row => do
  let input ← match row with
    | [0] => pure none
    | 1 :: chars => pure (some (String.ofList (chars.map fun x => Char.ofNat x.toNat)))
    | _ => throw (IO.userError "expected descriptor code points")
  return stringNonString input
