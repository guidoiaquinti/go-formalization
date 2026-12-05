import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Saferio.SliceCap

def main : IO Unit := runTuple fun row => do
  let [generic, width, size, count] := row
    | throw (IO.userError "expected generic flag, word width, size and count")
  let capacity := if generic == 1 then
    GoLean.Internal.Saferio.sliceCap width.toNat size.toNat count.toNat
    else GoLean.Internal.Saferio.sliceCapWithSize width.toNat size.toNat count.toNat
  return toString capacity
