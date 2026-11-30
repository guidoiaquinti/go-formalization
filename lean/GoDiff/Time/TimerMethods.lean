import GoLean.Time.TimerMethods
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def events (p : TimerPlan) : String :=
  String.intercalate "," (p.firstTwo.map toString)

private def describe {α : Type} (render : α → String) : Except String α → String
  | .error message => "panic:" ++ message
  | .ok value => render value

def main : IO Unit := runTuple fun row => do
  let [tag, now, duration] := row | throw (IO.userError "expected timer phase, fake time and duration")
  let phase := match tag with
    | 0 => TimerPhase.zero
    | 1 => .active
    | 2 => .due
    | 3 => .stopped
    | _ => .received
  let stop := describe (fun wasActive => s!"{wasActive},idle") (timerStop phase)
  let reset := describe (fun (wasActive, p) => s!"{wasActive},{events p},idle") (timerReset phase now duration)
  let stopTick := (tickerStop phase).map (fun _ => "idle") |>.getD "nil"
  let resetTick := describe events (tickerReset phase now duration)
  return s!"{stop}|{reset}|{stopTick}|{resetTick}"
