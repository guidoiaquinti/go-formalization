import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.EntrySwap

def main : IO Unit := runTuple fun row => do
  let [size, key, value] := row | throw (IO.userError "expected chain profile")
  let entries := (List.range size.toNat).map fun i => (Int.ofNat i, Int.ofNat (i * 21))
  let (previous, updated) := GoLean.Internal.Sync.entrySwap key value entries
  let render := fun label (chain : List (Int × Int)) =>
    String.intercalate " " (label :: chain.map (fun (k, v) => s!"{k}:{v}"))
  let compare := fun old =>
    let (swapped, chain) := GoLean.Internal.Sync.entryCompareAndSwap key old value (· == ·) entries
    render (toString swapped) chain
  let (deleted, remaining) := GoLean.Internal.Sync.entryLoadAndDelete key entries
  let compareDelete := fun old =>
    let (removed, chain) := GoLean.Internal.Sync.entryCompareAndDelete key old (· == ·) entries
    render (toString removed) chain
  return render (previous.map toString |>.getD "-") updated ++ " | " ++
    compare (key * 21) ++ " | " ++ compare (key * 21 + 1)
    ++ " | " ++ render (deleted.map toString |>.getD "-") remaining
    ++ " | " ++ compareDelete (key * 21) ++ " | " ++ compareDelete (key * 21 + 1)
