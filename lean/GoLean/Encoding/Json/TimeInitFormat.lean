import GoLean.Encoding.Json.IsLetterOrDigit

namespace GoLean.Encoding.Json

private def timeLayout : String → Option String
  | "ANSIC" => some "Mon Jan _2 15:04:05 2006"
  | "UnixDate" => some "Mon Jan _2 15:04:05 MST 2006"
  | "RubyDate" => some "Mon Jan 02 15:04:05 -0700 2006"
  | "RFC822" => some "02 Jan 06 15:04 MST"
  | "RFC822Z" => some "02 Jan 06 15:04 -0700"
  | "RFC850" => some "Monday, 02-Jan-06 15:04:05 MST"
  | "RFC1123" => some "Mon, 02 Jan 2006 15:04:05 MST"
  | "RFC1123Z" => some "Mon, 02 Jan 2006 15:04:05 -0700"
  | "RFC3339" => some "2006-01-02T15:04:05Z07:00"
  | "RFC3339Nano" => some "2006-01-02T15:04:05.999999999Z07:00"
  | "Kitchen" => some "3:04PM"
  | "Stamp" => some "Jan _2 15:04:05"
  | "StampMilli" => some "Jan _2 15:04:05.000"
  | "StampMicro" => some "Jan _2 15:04:05.000000"
  | "StampNano" => some "Jan _2 15:04:05.000000000"
  | "DateTime" => some "2006-01-02 15:04:05"
  | "DateOnly" => some "2006-01-02"
  | "TimeOnly" => some "15:04:05"
  | _ => none

/-- Go 1.27.0 encoding/json/v2/arshal_time.go:292–357 and
time/format.go:109–131. The custom marker is the platform's MaxUint. -/
def timeInitFormat (custom priorBase : Nat) (priorLayout format : String) :
    Bool × Nat × String :=
  match format.toList with
  | [] => (false, priorBase, priorLayout)
  | first :: chars =>
    let asciiLetter := ('a' ≤ first && first ≤ 'z') || ('A' ≤ first && first ≤ 'Z')
    if !asciiLetter then (true, custom, format)
    else match timeLayout format with
      | some layout =>
        (true, if format == "RFC3339" || format == "RFC3339Nano" then 0 else custom, layout)
      | none =>
        match format with
        | "unix" => (true, 1, priorLayout)
        | "unixmilli" => (true, 1000, priorLayout)
        | "unixmicro" => (true, 1000000, priorLayout)
        | "unixnano" => (true, 1000000000, priorLayout)
        | _ =>
          if chars.all (fun c => isTagLetterOrDigit (Int.ofNat c.toNat)) then
            (false, custom, priorLayout)
          else (true, custom, format)

theorem timeInitFormat_empty (custom base : Nat) (layout : String) :
    timeInitFormat custom base layout "" = (false, base, layout) := rfl

theorem timeInitFormat_unknownIdentifier (custom base : Nat) (layout : String) :
    timeInitFormat custom base layout "X" = (false, custom, layout) := rfl

theorem timeInitFormat_unixNano (custom base : Nat) (layout : String) :
    timeInitFormat custom base layout "unixnano" = (true, 1000000000, layout) := rfl

end GoLean.Encoding.Json
