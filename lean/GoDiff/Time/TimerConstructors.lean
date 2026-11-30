import GoLean.Time.TimerConstructors
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def events (p : TimerPlan) : String :=
  s!"{p.capacity}:" ++ String.intercalate "," (p.firstTwo.map toString)

def main : IO Unit := runTuple fun row => do
  let [now, duration] := row | throw (IO.userError "expected fake time and duration")
  let timer := events (newTimerPlan now duration)
  let after := events (afterPlan now duration)
  let ticker := (newTickerPlan now duration).map events |>.getD "panic"
  let tick := (tickPlan now duration).map events |>.getD "nil"
  return s!"{timer}|{after}|{ticker}|{tick}"
