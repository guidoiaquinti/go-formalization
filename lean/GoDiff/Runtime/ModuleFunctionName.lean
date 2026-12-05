import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.ModuleFunctionName

open GoLean.Runtime.ModuleFunctionName

def main : IO Unit := runTuple fun row => do
  let offset :: table := row | throw (IO.userError "incomplete module name profile")
  return "name:" ++ String.intercalate "," ((funcName offset.toNat (table.map Int.toNat)).map toString)
