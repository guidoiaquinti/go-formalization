import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolGetSlow

def main : IO Unit := runTuple fun row => do
  let [pid, a, b, size, c, d, p] := row | throw (IO.userError "expected pool configuration")
  let slot (tag : Int) := if tag ≤ 1 then none else some tag.toNat
  let (value, cleared, exhausted) :=
    GoLean.Sync.poolGetSlow pid.toNat ([a, b].map slot) (([c, d].map slot).take size.toNat) (slot p)
  return s!"{value.getD 0} {cleared} {exhausted}"
