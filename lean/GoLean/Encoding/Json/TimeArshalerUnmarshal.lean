import GoLean.Encoding.Json.ParseTimeUnix

namespace GoLean.Encoding.Json

inductive TimeUnmarshalFormat where
  | rfc3339 (loose : Bool) (parsed : Option (Int × Int))
  | custom (parsed : Option (Int × Int))
  | unix (width : Nat)

private def strictRFCError (input : List Nat) : String :=
  if input[12]? == some 58 then "hour"
  else if input[19]? == some 44 then "comma"
  else if input.getLast? != some 90 then
    if TimeLexical.parseDec2 (input.drop (input.length - 5)) ≥ 24 then "zone-hour"
    else if TimeLexical.parseDec2 (input.drop (input.length - 2)) ≥ 60 then "zone-minute"
    else "ok"
  else "ok"

/-- Go 1.27.0 arshal_time.go:394–430. Calendar parser results supply
normalized Unix seconds and nanoseconds. None represents a zero Go time
after a failed delegated parse. Strict checks run after updating the time. -/
def timeArshalerUnmarshal (input : List Nat) (format : TimeUnmarshalFormat) :
    Option (Int × Int) × String :=
  match format with
  | .rfc3339 _ none | .custom none => (none, "parse")
  | .rfc3339 loose (some value) => (some value, if loose then "ok" else strictRFCError input)
  | .custom (some value) => (some value, "ok")
  | .unix width =>
    match parseTimeUnix input width with
    | .error status => (none, status)
    | .ok value => (some value, "ok")

theorem timeArshalerUnmarshal_strictKeepsParsed (raw : List Nat) (value : Int × Int) :
    (timeArshalerUnmarshal raw (.rfc3339 false (some value))).1 = some value := rfl

theorem timeArshalerUnmarshal_looseSkipsChecks (raw : List Nat) (value : Int × Int) :
    timeArshalerUnmarshal raw (.rfc3339 true (some value)) = (some value, "ok") := rfl

end GoLean.Encoding.Json
