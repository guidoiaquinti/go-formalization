import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.EmitterState

open GoLean.Internal.Trace.Traceviewer

def main : IO Unit := runTuple fun row => do
  let [stored, candidate, start, stop, stamp, runnable, running, syscall, runtimeSyscall] := row
    | throw (IO.userError "expected emitter state and observation")
  let stored ← wordInput 64 stored
  let candidate ← wordInput 64 candidate
  let err := (emitterErr runnable running syscall runtimeSyscall).getD "-"
  return s!"{gomaxprocs stored.toNat.toUInt64 candidate.toNat.toUInt64}|{tsWithinRange start stop stamp}|{err}"
