import GoLean.Time.LocalFields
import GoLean.Time.DurationParse

namespace GoLean.Time

private def pad (width value : Nat) : String :=
  let digits := toString value
  String.ofList (List.replicate (width - digits.length) '0') ++ digits

private def yearString (y : Int) : String :=
  (if y < 0 then "-" else "") ++ pad 4 y.natAbs

private def fraction (nano : Nat) : String :=
  if nano == 0 then "" else
    "." ++ String.ofList ((pad 9 nano).toList.reverse.dropWhile (· == '0')).reverse

private def zoneDigits (offset : Int) : String :=
  let minutes := offset.tdiv 60
  (if minutes < 0 then "-" else "+") ++ pad 2 (minutes.natAbs / 60) ++ pad 2 (minutes.natAbs % 60)

def timeDebugString (width : Nat) (t : LocalFieldsInput) (zoneName : Octets) : Octets :=
  let (year, month, day) := timeDate width t
  let (hour, minute, sec) := timeClock t
  let (_, offset, _) := timeLocAbs t
  let zone := zoneDigits offset
  let calendar := s!"{yearString year}-{pad 2 month.toNat}-{pad 2 day} {pad 2 hour}:{pad 2 minute}:{pad 2 sec}"
  let mono := t.clock.ext.toInt
  let monotonic := if t.clock.wall.toNat ≥ 9223372036854775808 then
      s!" m={if mono < 0 then "-" else "+"}{mono.natAbs / 1000000000}.{pad 9 (mono.natAbs % 1000000000)}"
    else ""
  asciiText (calendar ++ fraction (clockNsec t.clock) ++ " " ++ zone ++ " ") ++
    (if zoneName.isEmpty then asciiText zone else zoneName) ++ asciiText monotonic

private def months : Array String :=
  #["January", "February", "March", "April", "May", "June", "July", "August", "September", "October",
    "November", "December"]

def timeGoDebugString (width : Nat) (t : LocalFieldsInput) (locTag : Nat) (locName : Octets) : Octets :=
  let (year, month, day) := timeDate width t
  let (hour, minute, sec) := timeClock t
  let monthText := (months[month.toNat - 1]?.map ("time." ++ ·)).getD (toString month)
  let location :=
    if locTag ≤ 1 then asciiText "time.UTC"
    else if locTag == 2 then asciiText "time.Local"
    else asciiText "time.Location(" ++ quoteTimeText locName ++ asciiText ")"
  asciiText s!"time.Date({year}, {monthText}, {day}, {hour}, {minute}, {sec}, {clockNsec t.clock}, " ++
    location ++ asciiText ")"

private def epoch : LocalFieldsInput := ⟨⟨0, 62135596800⟩, true, none, ⟨"UTC", 0⟩⟩

theorem timeDebugString_epoch :
    timeDebugString 64 epoch (asciiText "UTC") = asciiText "1970-01-01 00:00:00 +0000 UTC" := by decide

theorem timeGoDebugString_epoch :
    timeGoDebugString 64 epoch 1 [] = asciiText "time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)" := by decide

end GoLean.Time
