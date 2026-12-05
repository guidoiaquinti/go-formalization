import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.RuntimeSemrelease

def main : IO Unit := runTuple fun row => do
  let [count] := row | throw (IO.userError "expected semaphore permit count")
  let external := GoLean.Sync.runtimeSemrelease count.toNat
  let internal := GoLean.Internal.Sync.runtimeSemrelease count.toNat
  return s!"{external} {internal}"
