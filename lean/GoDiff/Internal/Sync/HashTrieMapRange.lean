import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.HashTrieMapRange

open GoLean.Internal.Sync

def main : IO Unit := runTuple fun row => do
  let [populated, stop, panicAtStop] := row | throw (IO.userError "expected iteration profile")
  let root : RangeTree Nat :=
    if populated == 0 then .empty else
      .siblings (.siblings (.chain [1, 0]) (.chain [2])) (.chain [3])
  let visit := fun (key : Nat) =>
    if Int.ofNat key != stop then .ok true
    else if panicAtStop == 1 then .error () else .ok false
  let (trace, result) := hashTrieMapRange visit root
  let outcome := match result with
    | .ok _ => "returned"
    | .error _ => "panic"
  let (iterTrace, iterResult) := hashTrieMapIter visit root
  let iterOutcome := match iterResult with
    | .ok completed => toString completed
    | .error _ => "panic"
  return String.intercalate " " (outcome :: trace.map toString) ++ " | " ++
    String.intercalate " " (iterOutcome :: iterTrace.map toString)
