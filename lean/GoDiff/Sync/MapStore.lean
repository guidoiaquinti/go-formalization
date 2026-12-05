import GoDiff.Math.Bits.Tuple
import GoLean.Sync.MapLoad

open GoLean.Sync

def main : IO Unit := runTuple fun row => do
  let key :: value :: keys := row | throw (IO.userError "expected key and value")
  let entries := keys.map (fun stored => (stored, if stored == 0 then 0 else stored + 1))
  let encode := fun stored : Option Int => stored.map toString |>.getD "-"
  let render := fun updated : List (Int × Int) =>
    String.intercalate " " ((List.range 5).map fun i => encode (mapLoad (Int.ofNat i) updated))
  let (previous, swapped) := mapSwap key value entries
  let (actual, loaded, retained) := mapLoadOrStore key value entries
  let (deleted, remaining) := mapLoadAndDelete key entries
  return render (mapStore key value entries) ++ " | " ++ encode previous ++ " " ++ render swapped
    ++ s!" | {actual} {loaded} " ++ render retained
    ++ " | " ++ encode deleted ++ " " ++ render remaining
    ++ " | " ++ render (mapDelete key entries)
