import GoLean.Time.ZoneFields
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def bound (t : LocatedTime) := s!"{t.words.wall.toNat},{t.words.ext.toNat},{t.loc}"

def main : IO Unit := runTuple fun row => do
  let [width, wall, ext, mode, west, east, absolute, full] := row |
    throw (IO.userError "expected raw time, zone and legacy fields")
  let clock : ClockWords := ⟨← wordInput 64 wall, ← wordInput 64 ext⟩
  let abs ← wordInput 64 absolute
  let sec := clockUnixSec clock
  let alpha : Int := -9223372036854775808
  let omega : Int := 9223372036854775807
  let before : ZoneResult := ⟨"before", west, alpha, 0, false⟩
  let after : ZoneResult := ⟨"after", east, 0, omega, true⟩
  let cache : Option ZoneCache :=
    if mode == 4 then some ⟨-86400, 0, ⟨before.name, before.offset⟩⟩
    else if mode == 5 then some ⟨0, 86400, ⟨after.name, after.offset⟩⟩
    else none
  let lookedUp : ZoneResult :=
    if mode < 3 then ⟨"UTC", 0, alpha, omega, false⟩
    else if sec < 0 then before else after
  let resolved :=
    if mode == 4 && -86400 ≤ sec && sec < 0 then {before with start := -86400}
    else if mode == 5 && 0 ≤ sec && sec < 86400 then {after with stop := 86400}
    else lookedUp
  let t : LocalFieldsInput := ⟨clock, mode < 2, cache, ⟨lookedUp.name, lookedUp.offset⟩⟩
  let loc := if mode < 2 then mode.toNat else 3
  let (z,o) := timeZone resolved
  let (start, stop) := timeZoneBounds loc resolved
  let (h,m,s) := legacyAbsClock abs
  let (year, month, day, yday) := legacyAbsDate width.toNat abs (full != 0)
  return s!"{z},{o}|{timeIsDST resolved}|{bound start}:{bound stop}|{(legacyTimeTimeAbs t).toNat}|{h},{m},{s}|{year},{month},{day},{yday}"
