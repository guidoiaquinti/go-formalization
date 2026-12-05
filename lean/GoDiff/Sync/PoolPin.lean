import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolPin

def main : IO Unit := runTuple fun row => do
  let [present, pid, size] := row | throw (IO.userError "expected receiver, P and local size")
  return match GoLean.Sync.poolPin (present == 1) pid.toNat size.toNat with
  | .panicNil => "nil Pool"
  | .cached index => s!"cached {index}"
  | .slow => "slow"
