import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.HashTrieMapLoad

open GoLean.Internal.Sync

def main : IO Unit := runTuple fun row => do
  let [populated, query] := row | throw (IO.userError "expected map and query profile")
  let children : Nat → Option (LoadNode Int Int) := fun index =>
    match index with
    | 0 => some (.entry [(1, 21), (0, 0)])
    | 1 => some (.entry [(2, 42)])
    | _ => none
  let root : Nat → Option (LoadNode Int Int) := fun index =>
    if populated == 1 && index == 0 then some (.indirect children) else none
  let first := if query == 3 then 1 else 0
  let second := if query == 2 then 1 else if query == 5 then 2 else 0
  let render := fun value : Option Int =>
    match value with
    | none => "0 false"
    | some stored => s!"{stored} true"
  let routed := match hashTrieMapLoad query root [first, second] with
    | .error _ => "panic"
    | .ok value => render value
  let chain := if populated == 1 then [(2, 42), (1, 21), (0, 0)] else []
  return routed ++ " | " ++ render (entryLookup query chain)
    ++ " | " ++ render (entryLookupWithValue query (query * 21 + 1) none chain)
    ++ " | " ++ render (entryLookupWithValue query (query * 21) (some (· == ·)) chain)
    ++ " | " ++ render (entryLookupWithValue query (query * 21 + 1) (some (· == ·)) chain)
