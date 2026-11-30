import GoLean.Time.CalendarConversion
import GoLean.Time.TimeCompare

namespace GoLean.Time

structure LocalZone where
  name : String
  offset : Int

structure ZoneCache where
  start : Int
  stop : Int
  zone : LocalZone

structure LocalFieldsInput where
  clock : ClockWords
  utc : Bool
  cached : Option ZoneCache
  lookedUp : LocalZone

private def zoneAt (t : LocalFieldsInput) (sec : Int) : LocalZone :=
  if t.utc then ⟨"UTC", 0⟩ else
    match t.cached with
    | some cache =>
      if cache.start ≤ sec && sec < cache.stop then cache.zone else t.lookedUp
    | none => t.lookedUp

private def withOffset (sec offset : Int) : BitVec 64 :=
  BitVec.ofInt 64 (sec + offset + 9223372028741760000)

def timeAbsSec (t : LocalFieldsInput) : BitVec 64 :=
  let sec := clockUnixSec t.clock
  withOffset sec (zoneAt t sec).offset

def timeLocAbs (t : LocalFieldsInput) : String × Int × BitVec 64 :=
  let sec := clockUnixSec t.clock
  let zone := zoneAt t sec
  (zone.name, zone.offset, withOffset sec zone.offset)

def timeClock (t : LocalFieldsInput) : Nat × Nat × Nat := absoluteClock (timeAbsSec t)

def timeHour (t : LocalFieldsInput) : Nat := (timeAbsSec t).toNat % 86400 / 3600

def timeMinute (t : LocalFieldsInput) : Nat := (timeAbsSec t).toNat % 3600 / 60

def timeSecond (t : LocalFieldsInput) : Nat := (timeAbsSec t).toNat % 60

private def daysOf (t : LocalFieldsInput) : BitVec 64 := BitVec.ofNat 64 (absoluteDays (timeAbsSec t))

def timeDate (wordSize : Nat) (t : LocalFieldsInput) : Int × Int × Nat :=
  dateFromAbsoluteDays wordSize (daysOf t)

def timeYear (wordSize : Nat) (t : LocalFieldsInput) : Int := (timeDate wordSize t).1

def timeMonth (t : LocalFieldsInput) : Int := (timeDate 64 t).2.1

def timeDay (t : LocalFieldsInput) : Nat := (timeDate 64 t).2.2

def timeWeekday (t : LocalFieldsInput) : Nat := absoluteWeekday (daysOf t)

def timeYearDay (wordSize : Nat) (t : LocalFieldsInput) : Int :=
  (yearDayFromAbsoluteDays wordSize (daysOf t)).2

private def epoch : LocalFieldsInput := ⟨⟨0, 62135596800⟩, true, none, ⟨"ignored", 123⟩⟩

private def nextHour : LocalFieldsInput :=
  {epoch with utc := false, cached := some ⟨0, 1, ⟨"fixed", 3661⟩⟩}

theorem timeAbsSec_epoch : timeAbsSec epoch = 9223372028741760000 := by decide

theorem timeLocAbs_cache : (timeLocAbs nextHour).1 = "fixed" ∧
    (timeLocAbs nextHour).2.1 = 3661 := by decide

theorem timeClock_offset : timeClock nextHour = (1, 1, 1) := by decide

theorem timeHour_offset : timeHour nextHour = 1 := by decide

theorem timeMinute_offset : timeMinute nextHour = 1 := by decide

theorem timeSecond_offset : timeSecond nextHour = 1 := by decide

theorem timeDate_epoch : timeDate 64 epoch = (1970, 1, 1) := by decide

theorem timeYear_epoch : timeYear 64 epoch = 1970 := by decide

theorem timeMonth_epoch : timeMonth epoch = 1 := by decide

theorem timeDay_epoch : timeDay epoch = 1 := by decide

theorem timeWeekday_epoch : timeWeekday epoch = 4 := by decide

theorem timeYearDay_epoch : timeYearDay 64 epoch = 1 := by decide

end GoLean.Time
