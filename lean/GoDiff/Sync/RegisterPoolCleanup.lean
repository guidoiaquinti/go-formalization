import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolCleanup

def main : IO Unit := runTuple fun row => do
  let [old, callback] := row | throw (IO.userError "expected old and new callback tags")
  let slot (tag : Int) := if tag = 0 then none else some tag
  return toString ((GoLean.Sync.registerPoolCleanup (slot old) (slot callback)).getD 0)
