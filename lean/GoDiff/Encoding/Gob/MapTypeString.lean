import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.MapTypeString

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let [names, rootKey, rootElem, childKey, childElem] := row
    | throw (IO.userError "expected two map descriptors")
  let (rootName, childName) := if names = 0 then ("Root", "Child")
    else if names = 1 then ("同", "同") else ("", "")
  let table : List MapDisplayDescriptor :=
    [.map rootName rootKey.toNat rootElem.toNat, .map childName childKey.toNat childElem.toNat,
      .leaf "int", .leaf "string"]
  let some rendered := mapTypeString table 0 | throw (IO.userError "unresolved descriptor graph")
  return rendered
