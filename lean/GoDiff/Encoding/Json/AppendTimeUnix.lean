import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.AppendTimeUnix

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let sec :: nsec :: width :: prefixBytes := row
    | throw (IO.userError "expected seconds, nanoseconds, and width")
  let output := appendTimeUnix (prefixBytes.map Int.toNat) sec nsec width.toNat
  return String.intercalate "," (output.map toString)
