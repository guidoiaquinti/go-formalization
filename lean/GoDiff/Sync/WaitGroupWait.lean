import GoDiff.Math.Bits.Tuple
import GoLean.Sync.WaitGroupWait

def main : IO Unit := runTuple fun row => do
  let [present, count, waiters, state] := row
    | throw (IO.userError "expected receiver, count, waiters and post-wake state")
  let counter := if present == 1 then some count.toNat else none
  return match GoLean.Sync.waitGroupWait counter waiters.toNat state.toNat with
  | .panicNil => "panic nil"
  | .immediate remaining => s!"immediate {remaining}"
  | .acquired registered reused => s!"acquired {registered} {reused}"
