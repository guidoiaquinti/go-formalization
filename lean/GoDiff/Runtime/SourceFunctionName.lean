import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.SourceFunctionName

open GoLean.Runtime.SourceFunctionName

def main : IO Unit := runTuple fun row => do
  let present :: offset :: table := row | throw (IO.userError "incomplete source name profile")
  let metadata := if present == 1 then some (table.map Int.toNat) else none
  return "name:" ++ String.intercalate "," ((name metadata offset.toNat).map toString)
