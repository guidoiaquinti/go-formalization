import GoLean.Time.LocalFields
import GoLean.Time.Location

namespace GoLean.Time

structure ZoneResult where
  name : String
  offset : Int
  start : Int
  stop : Int
  daylight : Bool

def timeZone (resolved : ZoneResult) : String × Int :=
  (resolved.name, resolved.offset)

def timeIsDST (resolved : ZoneResult) : Bool := resolved.daylight

def timeZoneBounds (loc : Nat) (resolved : ZoneResult) : LocatedTime × LocatedTime :=
  let bound := fun sec sentinel =>
    if sec == sentinel then ⟨⟨0, 0⟩, 0⟩
    else clockSetLoc ⟨⟨0, BitVec.ofInt 64 (sec+62135596800)⟩, 0⟩ loc
  (bound resolved.start (-9223372036854775808), bound resolved.stop 9223372036854775807)

def legacyTimeTimeAbs (t : LocalFieldsInput) : BitVec 64 :=
  timeAbsSec t - 26438400

def legacyAbsClock (abs : BitVec 64) : Nat × Nat × Nat :=
  absoluteClock (abs + 26438400)

def legacyAbsDate (width : Nat) (abs : BitVec 64) (_full : Bool) : Int × Int × Nat × Int :=
  let days := BitVec.ofNat 64 (absoluteDays (abs + 26438400))
  let (y,m,d) := dateFromAbsoluteDays width days
  let yd := (yearDayFromAbsoluteDays width days).2
  (y,m,d,yd-1)

private def utc := ZoneResult.mk "UTC" 0 (-9223372036854775808) 9223372036854775807 false
private def epoch : LocalFieldsInput := ⟨⟨0, 62135596800⟩, true, none, ⟨"ignored", 0⟩⟩

theorem timeZone_utc : timeZone utc = ("UTC", 0) := rfl

theorem timeIsDST_utc : timeIsDST utc = false := rfl

theorem timeZoneBounds_unbounded (loc : Nat) :
    (timeZoneBounds loc utc).1.words.ext = 0 ∧ (timeZoneBounds loc utc).2.loc = 0 := ⟨rfl,rfl⟩

theorem legacyTimeTimeAbs_epoch : legacyTimeTimeAbs epoch = 9223372028715321600 := by decide

theorem legacyAbsClock_epoch : legacyAbsClock 9223372028715321600 = (0,0,0) := by decide

theorem legacyAbsDate_epoch : legacyAbsDate 64 9223372028715321600 false = (1970,1,1,0) := by decide

end GoLean.Time
