import GoLean.Runtime.ByteString
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.ByteString

def main : IO Unit := runTuple fun row => do
  let mode :: scratch :: raw := row | throw (IO.userError "expected mode, scratch flag and bytes")
  let bytes := raw.map Int.toNat
  let result := if mode == 0 then slicebytetostring (scratch != 0) bytes
    else if mode == 1 then slicebytetostringtmp bytes else stringtoslicebyte (scratch != 0) bytes
  let storage := match result.storage with
    | .empty => 0
    | .staticByte => 1
    | .scratch => 2
    | .fresh => 3
    | .operand => 4
  return s!"{storage}|{result.clearsScratch}|{String.intercalate "," (result.bytes.map toString)}"
