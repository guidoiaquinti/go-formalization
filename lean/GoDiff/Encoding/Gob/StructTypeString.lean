import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.StructTypeString

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  if row == [-1] then
    return ":" ++ (structTypeString [] none).getD "unresolved"
  let [names, rootLength, rootFirst, rootSecond, childLength, childFirst, childSecond] := row
    | throw (IO.userError "expected struct graph profile")
  let (rootName, childName) := if names = 0 then ("Root", "Child")
    else if names = 1 then ("同", "同") else ("", "")
  let rootFields := [("First", rootFirst.toNat), ("節", rootSecond.toNat)].take rootLength.toNat
  let childFields := [("Z", childFirst.toNat), ("A", childSecond.toNat)].take childLength.toNat
  let table : List StructDisplayDescriptor :=
    [.struct rootName rootFields, .struct childName childFields, .leaf "int", .leaf "string"]
  let some rendered := structTypeString table (some 0)
    | throw (IO.userError "unresolved struct descriptor graph")
  return ":" ++ rendered
