import GoLean.Time.ClockRuntime
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def wire (t : LocatedTime) : String := s!"{t.words.wall.toNat},{t.words.ext.toNat},{t.loc}"

def main : IO Unit := runTuple fun row => do
  let [nano, wall, ext, duration, delta, mode] := row |
    throw (IO.userError "expected fake clock and target time")
  let count ← wordInput 64 nano
  let d := BitVec.ofInt 64 duration
  let delta := BitVec.ofInt 64 delta
  let target : LocatedTime := ⟨⟨← wordInput 64 wall,← wordInput 64 ext⟩,0⟩
  let current := timeNow (BitVec.ofNat 64 (count.toNat / 1000000000)) (count.toNat % 1000000000) 0 0
  let sent := (sendTime current delta (mode == 1)).map wire |>.getD (if mode == 2 then "full" else "nil")
  return s!"{wire current}|{(timeSince target current 0 true).toInt}|{(timeUntil target current 0 true).toInt}|{(timerWhen count d).toInt}|{sent}"
