import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.MutexLockSlow

def main : IO Unit := runTuple fun row => do
  let [initial] := row | throw (IO.userError "expected initial mutex state")
  let (next, wait, handoff) := GoLean.Internal.Sync.mutexLockSlow (BitVec.ofNat 32 initial.toNat)
  let final := handoff.map (fun n => toString n.toNat)
  return s!"{next.toNat} {wait} {final.getD "-"}"
