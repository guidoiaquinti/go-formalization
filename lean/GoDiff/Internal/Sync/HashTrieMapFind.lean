import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.HashTrieMapFind

open GoLean.Internal.Sync

def main : IO Unit := runTuple fun row => do
  let [key, mode, width] := row | throw (IO.userError "expected key, comparator mode and hash width")
  let children : Nat → Option (LoadNode Int Int) := fun index =>
    if index == 1 then some (.entry [(1, 21), (0, 0)]) else none
  let root : Nat → Option (LoadNode Int Int) := fun index =>
    if index == 0 then some (.indirect children) else none
  let first := if key == 3 then 1 else 0
  let second := if key == 4 then 2 else 1
  let value := key * 21 + (if mode == 2 then 1 else 0)
  let equal := if mode == 0 then none else some (fun (a b : Int) => a == b)
  match hashTrieMapFind key value equal root (first :: second :: List.replicate (width.toNat - 2) 0) with
  | .error _ => return "panic"
  | .ok none => return "miss"
  | .ok (some remaining) => return s!"hit {remaining * 4}"
