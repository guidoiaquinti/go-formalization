import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.FunctionFile

open GoLean.Runtime.FunctionFile

def main : IO Unit := runTuple fun row => do
  let present :: unit :: file :: length :: tables := row
    | throw (IO.userError "incomplete function file profile")
  let offsets := (tables.take length.toNat).map Int.toNat
  let names := (tables.drop length.toNat).map Int.toNat
  let filename := fileName (if present == 1 then some unit.toNat else none) file.toNat offsets names
  return "name:" ++ String.intercalate "," (filename.map toString)
