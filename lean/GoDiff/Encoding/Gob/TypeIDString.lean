import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.TypeIDString

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let [query, nameIndex, length, scalarId, arrayId, sliceId, mapId, intId, stringId] := row
    | throw (IO.userError "expected query and descriptor table profile")
  let names := #["", "Plain", "節", "<nil>"]
  let some name := names[nameIndex.toNat]? | throw (IO.userError "unknown descriptor name")
  let slots := [(scalarId, name), (arrayId, s!"[{length}]int"), (sliceId, "[]string"),
    (mapId, "map[int]string"), (intId, "int"), (stringId, "string")]
  let display : Nat → Option String := fun id =>
    (slots.find? fun (slot, _) => slot == Int.ofNat id).map Prod.snd
  return ":" ++ typeIdString display query
