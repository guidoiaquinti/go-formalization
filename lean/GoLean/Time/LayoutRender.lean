import GoLean.Time.LayoutScan
import GoLean.Time.RFC3339Encode
import GoLean.Time.DurationParse

namespace GoLean.Time

private def monthNames : Array String :=
  #["January", "February", "March", "April", "May", "June", "July", "August", "September",
    "October", "November", "December"]

private def dayNames : Array String :=
  #["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"]

private def number (n : Int) (width : Nat := 0) : Octets :=
  (appendInteger ⟨[],[],false⟩ n width).visible

private def alignedOffset (offset : Int) (code : Nat) : Octets :=
  if offset == 0 && code ≤ 28 then [90]
  else
    let zone := offset.tdiv 60
    let hour := number (Int.ofNat (zone.natAbs / 60)) 2
    let colon : Octets := if [27,28,32,33].contains code then [58] else []
    let minute := if [26,31].contains code then [] else colon ++ number (Int.ofNat (zone.natAbs % 60)) 2
    let sec := if [25,28,30,33].contains code then
      colon ++ number ((if zone < 0 then -offset else offset).tmod 60) 2 else []
    [if zone < 0 then 45 else 43] ++ hour ++ minute ++ sec

private def renderToken (width : Nat) (t : LocalFieldsInput) (zoneName : Octets) (code : Nat) : Octets :=
  let (year, month, day) := timeDate width t
  let (hr, min, sec) := timeClock t
  let hr12 := if hr % 12 == 0 then 12 else hr % 12
  let monthName := asciiText (monthNames[month.toNat - 1]?.getD "")
  let dayName := asciiText (dayNames[timeWeekday t]?.getD "")
  let yday := timeYearDay width t
  let offset := (timeLocAbs t).2.1
  match code % 65536 with
  | 257 => monthName
  | 258 => monthName.take 3
  | 259 => number month
  | 260 => number month 2
  | 261 => dayName
  | 262 => dayName.take 3
  | 263 => number day
  | 264 => (if day < 10 then [32] else []) ++ number day
  | 265 => number day 2
  | 522 => (if yday < 10 then [32,32] else if yday < 100 then [32] else []) ++ number yday
  | 523 => number yday 3
  | 1036 => number hr 2
  | 1037 => number hr12
  | 1038 => number hr12 2
  | 1039 => number min
  | 1040 => number min 2
  | 1041 => number sec
  | 1042 => number sec 2
  | 275 => number year 4
  | 276 => number (Int.ofNat (year.natAbs % 100)) 2
  | 1045 => asciiText (if hr ≥ 12 then "PM" else "AM")
  | 1046 => asciiText (if hr ≥ 12 then "pm" else "am")
  | 23 => if zoneName.isEmpty then alignedOffset offset 29 else zoneName
  | 24 | 25 | 26 | 27 | 28 | 29 | 30 | 31 | 32 | 33 => alignedOffset offset (code % 65536)
  | 34 | 35 => (appendNanoseconds ⟨[],[],false⟩ (clockNsec t.clock) (BitVec.ofNat 32 code)).visible
  | _ => []

private def formatTail (width : Nat) (t : LocalFieldsInput) (zoneName : Octets) :
    Nat → Octets → Octets
  | 0, _ => []
  | fuel + 1, layout =>
    let (literal, code, rest) := nextStdChunk layout
    if code == 0 then literal
    else literal ++ renderToken width t zoneName code ++ formatTail width t zoneName fuel rest

def timeAppendFormatGeneral (width : Nat) (t : LocalFieldsInput) (zoneName initial layout : Octets) : Octets :=
  initial ++ formatTail width t zoneName (layout.length + 1) layout

def timeAppendFormat (width : Nat) (t : LocalFieldsInput) (zoneName initial layout : Octets) : Octets :=
  if layout == asciiText "2006-01-02T15:04:05Z07:00" then
    (appendRFC3339 width t ⟨initial,[],false⟩ false).visible
  else if layout == asciiText "2006-01-02T15:04:05.999999999Z07:00" then
    (appendRFC3339 width t ⟨initial,[],false⟩ true).visible
  else timeAppendFormatGeneral width t zoneName initial layout

def timeFormat (width : Nat) (t : LocalFieldsInput) (zoneName layout : Octets) : Octets :=
  timeAppendFormat width t zoneName [] layout

private def epoch : LocalFieldsInput := ⟨⟨0,62135596800⟩,true,none,⟨"UTC",0⟩⟩

theorem timeAppendFormatGeneral_literal :
    timeAppendFormatGeneral 64 epoch [] [1] [2,3] = [1,2,3] := rfl

theorem timeAppendFormat_empty : timeAppendFormat 64 epoch [] [7] [] = [7] := rfl

theorem timeFormat_epoch :
    timeFormat 64 epoch [] (asciiText "2006") = asciiText "1970" := by decide

end GoLean.Time
