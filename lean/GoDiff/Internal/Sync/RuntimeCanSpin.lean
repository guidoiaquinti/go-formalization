import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.RuntimeCanSpin

def main : IO Unit := runTuple fun row => do
  let [iteration, cpus, ps, idle, spinning, queue] := row
    | throw (IO.userError "expected iteration, scheduler counts and queue flag")
  return toString (GoLean.Internal.Sync.runtimeCanSpin iteration cpus.toNat ps.toNat idle.toNat
    spinning.toNat (queue == 1))
