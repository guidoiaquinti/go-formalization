import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolChainPushHead

def main : IO Unit := runTuple fun row => do
  let [size, accepted] := row | throw (IO.userError "expected capacity and acceptance")
  let capacity := if size = 0 then none else some size.toNat
  return match GoLean.Sync.poolChainPushHead capacity (accepted == 1) with
  | .initialize n => s!"init {n}"
  | .reuse n => s!"reuse {n}"
  | .grow n => s!"grow {n}"
