import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.AssertSortedMethods

open GoLean.Go.Types.AssertSortedMethods

def main : IO Unit := runTuple fun row => do
  let _ :: methods := row | throw (IO.userError "missing method list length")
  return match assertSortedMethods (methods.map Int.toNat) with
  | .error message => message
  | .ok () => "returned normally"
