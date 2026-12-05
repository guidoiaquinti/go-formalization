import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeExportedMethods

open GoLean.Reflect.TypeExportedMethods

def main : IO Unit := runTuple fun row => do
  let present :: count :: table := row |
    throw (IO.userError "expected uncommon presence, exported count and method entries")
  return match exportedMethods (if present == 0 then none else some (table.map Int.toNat)) count.toNat with
  | none => "nil"
  | some methods => s!"{methods.capacity}:" ++ String.intercalate "," (methods.entries.map toString)
