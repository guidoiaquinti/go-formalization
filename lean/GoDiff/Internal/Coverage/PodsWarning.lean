import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.PodsWarning

open GoLean.Internal.Coverage.Pods

def main : IO Unit := runTuple fun row => do
  let _length :: bytes := row | throw (IO.userError "expected length and formatted bytes")
  return String.intercalate "," ((warning (bytes.map Int.toNat)).map toString)
