import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.RawFunctionName

open GoLean.Runtime.RawFunctionName

def main : IO Unit := runTuple fun row => do
  let valid :: offset :: table := row | throw (IO.userError "incomplete raw name profile")
  return "name:" ++ String.intercalate "," ((funcname (valid == 1) offset.toNat (table.map Int.toNat)).map toString)
