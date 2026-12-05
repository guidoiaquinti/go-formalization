import GoDiff.Math.Bits.Tuple
import GoLean.Sync.NotifyListAdd

def main : IO Unit := runTuple fun row => do
  let [initial] := row | throw (IO.userError "expected wait counter")
  let wait ← wordInput 32 initial
  let (ticket, next) := GoLean.Sync.notifyListAdd wait
  return s!"{ticket.toNat} {next.toNat}"
