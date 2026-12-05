import GoDiff.Math.Bits.Tuple
import GoLean.Sync.NotifyListNotifyOne

def main : IO Unit := runTuple fun row => do
  let [wait, notified] := row | throw (IO.userError "expected wait and notify counters")
  let wait ← wordInput 32 wait
  let notified ← wordInput 32 notified
  let one := GoLean.Sync.notifyListNotifyOne wait notified
  let all := GoLean.Sync.notifyListNotifyAll wait notified
  return s!"{one.toNat} {all.toNat}"
