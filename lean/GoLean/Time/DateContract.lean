import GoLean.Time.DateComponents
import GoLean.Time.LocalFields
import GoLean.Time.EpochUnits
import GoLean.Time.Location

namespace GoLean.Time

structure CivilInput where
  year : Int
  month : Int
  day : Int
  hour : Int
  minute : Int
  second : Int
  nano : Int

structure OffsetInterval where
  offset : Int
  first : Int
  stop : Int

private def signed (width : Nat) (x : Int) : Int := (BitVec.ofInt width x).toInt

def dateTime (width : Nat) (c : CivilInput) (loc : Nat) (lookup : Int → OffsetInterval) :
    Option LocatedTime :=
  if loc == 0 then none else
    let (year, month) := normalizeFields width c.year (signed width (c.month - 1)) 12
    let (second, nano) := normalizeFields width c.second c.nano 1000000000
    let (minute, second) := normalizeFields width c.minute second 60
    let (hour, minute) := normalizeFields width c.hour minute 60
    let (day, hour) := normalizeFields width c.day hour 24
    let days := dateToAbsoluteDays (BitVec.ofInt 64 year) (month.toNat + 1) day
    let unix := signed 64 (Int.ofNat days * 86400 + hour * 3600 + minute * 60 + second - 9223372028741760000)
    let first := lookup unix
    let candidate := signed 64 (unix - first.offset)
    let offset := if first.offset != 0 && (candidate < first.first || candidate ≥ first.stop)
      then (lookup candidate).offset else first.offset
    some (clockSetLoc ⟨unixTime (BitVec.ofInt 64 (unix - offset)) (BitVec.ofInt 32 nano), 0⟩ loc)

def timeAddDate (width : Nat) (t : LocalFieldsInput) (loc : Nat) (lookup : Int → OffsetInterval)
    (years months days : Int) : Option LocatedTime :=
  let (y,m,d) := timeDate width t
  let (h,min,s) := timeClock t
  dateTime width ⟨signed width (y+years), signed width (m+months), signed width (Int.ofNat d+days),
    Int.ofNat h, Int.ofNat min, Int.ofNat s, Int.ofNat (clockNsec t.clock)⟩
    (if loc == 0 then 1 else loc) lookup

def timeISOWeek (width : Nat) (t : LocalFieldsInput) : Int × Int :=
  let days := BitVec.ofNat 64 (absoluteDays (timeAbsSec t))
  let shift := 4 - Int.ofNat (absoluteWeekday (days-1)+1)
  let thu := days + BitVec.ofInt 64 shift
  let (y, yd) := yearDayFromAbsoluteDays width thu
  (y, (yd-1).tdiv 7 + 1)

private def utc (_ : Int) : OffsetInterval := ⟨0, -9223372036854775808, 9223372036854775807⟩
private def epoch : LocalFieldsInput := ⟨⟨0, 62135596800⟩, true, none, ⟨"UTC", 0⟩⟩

theorem dateTime_nil (w : Nat) (c : CivilInput) (lookup : Int → OffsetInterval) :
    dateTime w c 0 lookup = none := rfl

theorem timeAddDate_epoch :
    (timeAddDate 64 epoch 0 utc 0 0 1).map (·.words.ext.toNat) = some 62135683200 := by decide

theorem timeISOWeek_epoch : timeISOWeek 64 epoch = (1970,1) := by decide

end GoLean.Time
