import GoLean.Time.TimerCallbacks
import GoDiff.Math.Bits.Tuple

open GoLean.Time

def main : IO Unit := runTuple fun row => do
  let [now, duration, cancel, tag, seq, delta] := row |
    throw (IO.userError "expected callback timer inputs")
  let timer := afterFunc now duration
  let first := timer.delivery (cancel != 0 && duration > 0)
  let result := first.map toString |>.getD "stopped"
  let later := if timer.period == 0 then "idle"
    else first.map (fun deadline => toString (deadline + timer.period)) |>.getD "idle"
  let arg := match tag with
    | 0 => CallbackKind.function
    | 1 => .absent
    | 2 => .namedFunction
    | _ => .other
  let callback := match goFunc arg seq.toNat delta with
    | .spawn => "spawn"
    | .typeAssertion => "assert"
  return s!"{timer.hasChannel},{result},{later}|{callback}"
