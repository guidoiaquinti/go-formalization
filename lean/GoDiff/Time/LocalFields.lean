import GoLean.Time.LocalFields
import GoDiff.Math.Bits.Tuple

open GoLean.Time

def main : IO Unit := runTuple fun row => do
  let [width, wall, ext, mode, west, east] := row | throw (IO.userError "expected time words and zone profile")
  let clock : ClockWords := ⟨← wordInput 64 wall, ← wordInput 64 ext⟩
  let before : LocalZone := ⟨"before", west⟩
  let after : LocalZone := ⟨"after", east⟩
  let lookup : LocalZone := if mode < 3 then ⟨"UTC", 0⟩
    else if clockUnixSec clock < 0 then before else after
  let cached : Option ZoneCache :=
    if mode == 4 then some ⟨-86400, 0, before⟩
    else if mode == 5 then some ⟨0, 86400, after⟩
    else none
  let t : LocalFieldsInput := ⟨clock, mode < 2, cached, lookup⟩
  let (zone, offset, zoneAbs) := timeLocAbs t
  let (y, m, d) := timeDate width.toNat t
  let (h, minute, s) := timeClock t
  return s!"{(timeAbsSec t).toNat}|{zone},{offset},{zoneAbs.toNat}|{y},{m},{d}|{timeYear width.toNat t}|{timeMonth t}|{timeDay t}|{timeWeekday t}|{timeYearDay width.toNat t}|{h},{minute},{s}|{timeHour t}|{timeMinute t}|{timeSecond t}"
