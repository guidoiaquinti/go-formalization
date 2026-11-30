import GoLean.Time.DateContract
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def wire : Option LocatedTime → String
  | none => "panic"
  | some t => s!"{t.words.wall.toNat},{t.words.ext.toNat},{t.loc}"

def main : IO Unit := runTuple fun row => do
  let [width, wall, ext, mode, west, east, y,m,d,h,min,s,n,dy,dm,dd] := row |
    throw (IO.userError "expected raw time, civil fields and offsets")
  let width := width.toNat
  let clock : ClockWords := ⟨← wordInput 64 wall, ← wordInput 64 ext⟩
  let loc := if mode < 2 then mode.toNat else 3
  let lookup : Int → OffsetInterval := fun sec =>
    if mode < 2 then ⟨0,-9223372036854775808,9223372036854775807⟩
    else if sec < 0 then ⟨west,-9223372036854775808,0⟩ else ⟨east,0,9223372036854775807⟩
  let t : LocalFieldsInput := ⟨clock,mode < 2,none,⟨"", (lookup (clockUnixSec clock)).offset⟩⟩
  let (iy,iw) := timeISOWeek width t
  return s!"{wire (dateTime width ⟨y,m,d,h,min,s,n⟩ loc lookup)}|{wire (timeAddDate width t loc lookup dy dm dd)}|{iy},{iw}"
