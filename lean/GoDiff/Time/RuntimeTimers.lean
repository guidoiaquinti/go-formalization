import GoLean.Time.RuntimeTimers
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def wire (plan : RuntimeTimerPlan) : String :=
  String.intercalate ";" (plan.observed.map fun time => s!"{time}:{plan.argument}:0:0")

def main : IO Unit := runTuple fun row => do
  let [status, first, replacement, period, argument, channel] := row.map Int.toNat |
    throw (IO.userError "expected phase, delays, period, argument token and channel mode")
  let phase := if status == 0 then CallbackTimerPhase.active
    else if status == 1 then .expired else .stopped
  let old := newRuntimeTimer 0 first 0 argument
  let (active, reset) := resetRuntimeTimer phase old (if phase == .expired then first else 0) replacement period
  let channel := (syncTimer (if channel == 0 then none else some channel)).getD 0
  return s!"{channel}|{wire (newRuntimeTimer 0 first period argument)}|{stopRuntimeTimer phase}:false|{active}:{wire reset}"
