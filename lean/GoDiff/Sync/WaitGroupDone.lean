import GoDiff.Math.Bits.Tuple
import GoLean.Sync.WaitGroupDone

def main : IO Unit := runTuple fun row => do
  let [present, count, waiters] := row | throw (IO.userError "expected receiver, count and waiters")
  let counter := if present == 1 then some count.toNat else none
  return match GoLean.Sync.waitGroupDone counter waiters.toNat with
  | .panicNil => "panic nil"
  | .panicNegative count waiters => s!"panic {count} {waiters}"
  | .done count waiters released => s!"done {count} {waiters} {released}"
