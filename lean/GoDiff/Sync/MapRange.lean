import GoDiff.Math.Bits.Tuple
import GoLean.Sync.MapRange

def main : IO Unit := runTuple fun row => do
  let [size, stop, panicAtStop] := row | throw (IO.userError "expected iteration profile")
  let visit := fun (index : Nat) =>
    if Int.ofNat (index + 1) != stop then .ok true
    else if panicAtStop == 1 then .error () else .ok false
  let (trace, result) := GoLean.Sync.mapRange visit (List.range size.toNat)
  let outcome := match result with
    | .ok _ => "returned"
    | .error _ => "panic"
  return s!"{trace.length} {outcome}"
