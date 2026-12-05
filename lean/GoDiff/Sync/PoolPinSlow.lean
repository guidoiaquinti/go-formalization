import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolPinSlow

def main : IO Unit := runTuple fun row => do
  let [pid, size, gomaxprocs, hasLocal] := row
    | throw (IO.userError "expected P, local size, GOMAXPROCS and local presence")
  let (allocated, registered, newSize, index) :=
    GoLean.Sync.poolPinSlow pid.toNat size.toNat gomaxprocs.toNat (hasLocal == 1)
  return s!"{allocated} {registered} {newSize} {index}"
