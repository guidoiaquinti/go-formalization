import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolCleanup

def main : IO Unit := runTuple fun row => do
  let [init, old, current, localCache, victim] := row
    | throw (IO.userError "expected registrations and cache tags")
  let cache (n : Int) := if n = 0 then none else some n
  let cleanup ← if init == 1 then
    match GoLean.Sync.poolInit (α := Int) none with
    | none => throw (IO.userError "missing startup cleanup callback")
    | some callback => pure callback
    else pure GoLean.Sync.poolCleanup
  let (nextLocal, nextVictim, nextOld, nextCurrent) :=
    cleanup (old == 1) (current == 1) (cache localCache) (cache victim)
  return s!"{nextLocal.getD 0} {nextVictim.getD 0} {nextOld} {nextCurrent}"
