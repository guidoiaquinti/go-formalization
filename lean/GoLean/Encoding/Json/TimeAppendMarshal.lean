import GoLean.Encoding.Json.AppendTimeUnix

namespace GoLean.Encoding.Json

inductive TimeMarshalLayout where
  | rfc3339 (formatted : List Nat)
  | custom (formatted : List Nat)
  | unix (sec nano : Int) (width : Nat)

/-- Go 1.27.0 arshal_time.go:368–392. Calendar formatting is supplied.
RFC outputs must have the minimum length of a timestamp returned by an
RFC 3339 layout. An RFC validation failure returns only the new suffix. -/
def timeAppendMarshal (out : List Nat) (layout : TimeMarshalLayout) : List Nat × String :=
  match layout with
  | .custom formatted => (out ++ formatted, "ok")
  | .unix sec nano width => (appendTimeUnix out sec nano width, "ok")
  | .rfc3339 formatted =>
    if formatted[4]? != some 45 then (formatted, "year")
    else if formatted.getLast? != some 90 then
      let extra := formatted[formatted.length - 6]?.getD 0
      let hour := TimeLexical.parseDec2 (formatted.drop (formatted.length - 5))
      if (48 ≤ extra && extra ≤ 57) || hour ≥ 24 then (formatted, "zone")
      else (out ++ formatted, "ok")
    else (out ++ formatted, "ok")

theorem timeAppendMarshal_yearErrorDropsPrefix (out formatted : List Nat)
    (invalid : formatted[4]? ≠ some 45) :
    timeAppendMarshal out (.rfc3339 formatted) = (formatted, "year") := by
  simp [timeAppendMarshal, invalid]

theorem timeAppendMarshal_customKeepsPrefix (out formatted : List Nat) :
    timeAppendMarshal out (.custom formatted) = (out ++ formatted, "ok") := rfl

end GoLean.Encoding.Json
