import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.HashTrieMapExpand

open GoLean.Internal.Sync

def main : IO Unit := runTuple fun row => do
  let [depth, oldSlot, newSlot] := row | throw (IO.userError "expected depth and hash digits")
  let digits := List.replicate depth.toNat (0, 0) ++ [(oldSlot.toNat, newSlot.toNat)]
  match hashTrieMapExpand (oldSlot == newSlot) digits with
  | .collision => return "collision"
  | .exhausted => return "panic"
  | .split shared oldIndex newIndex => return s!"split {shared.length} {oldIndex} {newIndex}"
