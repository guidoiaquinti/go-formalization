import GoDiff.Math.Bits.Tuple
import GoLean.Sync.NotifyListWait

def main : IO Unit := runTuple fun row => do
  let [ticket, notified] := row | throw (IO.userError "expected ticket and notify counter")
  let ticket ← wordInput 32 ticket
  let notified ← wordInput 32 notified
  return toString (GoLean.Sync.notifyListWait ticket notified)
