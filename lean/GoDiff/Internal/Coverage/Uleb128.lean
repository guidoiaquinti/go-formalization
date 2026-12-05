import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.Uleb128

open GoLean.Internal.Coverage.Uleb128

def main : IO Unit := runTuple fun row => do
  let word :: initial := row | throw (IO.userError "expected uint and prefix bytes")
  let output := appendUleb128 (initial.map Int.toNat) word.toNat
  return String.intercalate " " (output.map toString)
