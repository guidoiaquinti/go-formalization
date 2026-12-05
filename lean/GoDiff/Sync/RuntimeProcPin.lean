import GoDiff.Math.Bits.Tuple
import GoLean.Sync.RuntimeProcPin

def main : IO Unit := runTuple fun row => do
  let [pid, depth] := row | throw (IO.userError "expected processor ID and current pin depth")
  let (nextPid, nextDepth) := GoLean.Sync.runtimeProcPin pid.toNat depth.toNat
  return s!"{nextPid} {nextDepth}"
