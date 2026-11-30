import GoLean.Runtime.SliceCapacity
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.SliceCapacity

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, size, noscan] => return toString (roundupsize size.toNat (noscan != 0))
  | [1, requested, capacity] =>
    let some capacity := nextslicecap requested capacity |
      throw (IO.userError "runtime slice growth exhausted its loop budget")
    return toString capacity
  | _ => throw (IO.userError "invalid runtime slice capacity fixture")
