import GoDiff.Math.Bits.Tuple
import GoLean.Sync.WaitGroupGo

def main : IO Unit := runTuple fun row => do
  let [present, count, goexit] := row | throw (IO.userError "expected receiver, count and exit mode")
  let counter := if present == 1 then some count.toNat else none
  let exit := if goexit == 1 then GoLean.Sync.WaitGroupGoExit.goexit else .returned
  return match GoLean.Sync.waitGroupGo counter exit with
  | none => "panic"
  | some (active, completed) => s!"{active} {completed}"
