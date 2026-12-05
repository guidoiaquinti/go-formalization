import GoDiff.Math.Bits.Tuple
import GoLean.Sync.CondSignal

def main : IO Unit := runTuple fun row => do
  let [valid, pending] := row | throw (IO.userError "expected checker and ticket count")
  let render := fun (observation : Nat × Except Unit Unit) =>
    let (remaining, result) := observation
    let outcome := match result with
      | .ok _ => "returned"
      | .error _ => "panic"
    s!"{remaining} {outcome}"
  return render (GoLean.Sync.condSignal (valid == 1) pending.toNat) ++ " | " ++
    render (GoLean.Sync.condBroadcast (valid == 1) pending.toNat)
