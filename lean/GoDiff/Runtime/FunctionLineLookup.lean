import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.FunctionLineLookup

open GoLean.Runtime.FunctionLineLookup

def main : IO Unit := runTuple fun row => do
  let valid :: number :: line :: size :: name := row
    | throw (IO.userError "incomplete function line profile")
  let (file, resultLine) := functionLine (valid == 1) number line size.toNat (name.map Int.toNat)
  return s!"{resultLine}:" ++ String.intercalate "," (file.map toString)
