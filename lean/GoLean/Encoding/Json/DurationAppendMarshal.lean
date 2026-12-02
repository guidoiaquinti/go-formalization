import GoLean.Encoding.Json.DurationISO8601
import GoLean.Encoding.Json.DurationBase10
import GoLean.Time.DurationText

namespace GoLean.Encoding.Json

inductive DurationFormat where
  | units
  | iso8601
  | decimal (width : Nat)

/-- Go 1.27.0 encoding/json/v2/arshal_time.go:255–264.
The decimal constructor represents base 10^width. The returned Go error
is nil for each supported representation. -/
def appendMarshaledDuration (out : List Nat) (duration : Int) (format : DurationFormat) :
    List Nat :=
  match format with
  -- The microsecond unit contains a multibyte UTF-8 character.
  | .units => out ++ (GoLean.Time.durationString duration).toUTF8.data.toList.map UInt8.toNat
  | .iso8601 => appendDurationISO8601 out duration
  | .decimal width => appendDurationBase10 out duration width

theorem appendMarshaledDuration_microsecondUnits (out : List Nat) :
    appendMarshaledDuration out (-1000) .units = out ++ [45, 49, 194, 181, 115] := rfl

theorem appendMarshaledDuration_zeroISO (out : List Nat) :
    appendMarshaledDuration out 0 .iso8601 = out ++ [80, 84, 48, 83] := rfl

end GoLean.Encoding.Json
