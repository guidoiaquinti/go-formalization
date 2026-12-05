import GoDiff.Math.Bits.Tuple
import GoLean.Sync.WaitGroupAdd

def main : IO Unit := runTuple fun row => do
  let [present, count, waiters, delta] := row
    | throw (IO.userError "expected receiver, count, waiters and delta")
  let counter := if present == 1 then some count else none
  return match GoLean.Sync.waitGroupAdd counter waiters.toNat delta with
  | .panicNil => "nil"
  | .panicNegative count remaining => s!"negative {count} {remaining} 0"
  | .panicMisuse count remaining => s!"misuse {count} {remaining} 0"
  | .done count remaining released => s!"done {count} {remaining} {released}"
