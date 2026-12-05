import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.HashTrieMapStore

def main : IO Unit := runTuple fun row => do
  let key :: keys := row | throw (IO.userError "expected target and initial keys")
  let entries := keys.map (fun k => (k, 10 + k))
  let render := fun updated : List (Int × Int) =>
    String.intercalate " " ((List.range 4).map fun i =>
      (GoLean.Sync.mapLoad (Int.ofNat i) updated).map toString |>.getD "-")
  let stored := GoLean.Internal.Sync.hashTrieMapStore key (-1) entries
  let (previous, swapped) := GoLean.Internal.Sync.hashTrieMapSwap key (-1) entries
  let (actual, loaded, retained) := GoLean.Internal.Sync.hashTrieMapLoadOrStore key (-1) entries
  let (deleted, remaining) := GoLean.Internal.Sync.hashTrieMapLoadAndDelete key entries
  let compareDelete := fun old =>
    let (removed, after) := GoLean.Internal.Sync.hashTrieMapCompareAndDelete key old entries
    s!"{removed} " ++ render after
  let compareSwap := fun old =>
    let (changed, after) := GoLean.Internal.Sync.hashTrieMapCompareAndSwap key old (-1) entries
    s!"{changed} " ++ render after
  return render stored ++ " | " ++ (previous.map toString |>.getD "-") ++ " " ++ render swapped
    ++ s!" | {actual} {loaded} " ++ render retained
    ++ " | " ++ (deleted.map toString |>.getD "-") ++ " " ++ render remaining
    ++ " | " ++ render (GoLean.Internal.Sync.hashTrieMapDelete key entries)
    ++ " | " ++ compareDelete (10 + key) ++ " | " ++ compareDelete (-1)
    ++ " | " ++ compareSwap (10 + key) ++ " | " ++ compareSwap (-2)
