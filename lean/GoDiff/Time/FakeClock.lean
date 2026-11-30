import GoLean.Time.FakeClock
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def observe (now : Int) : String :=
  let (sec,nsec,mono) := runtimeNow (some now) (0,0,0)
  s!"{runtimeNano (some now) 0},{sec},{nsec},{mono},{runtimeIsBubbled (some now)}"

def main : IO Unit := runTuple fun row => do
  let [now, duration] := row | throw (IO.userError "expected fake clock and sleep duration")
  return s!"{runtimeIsBubbled none}|{observe now}|{observe (sleepFakeClock now duration)}"
