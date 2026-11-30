namespace GoLean.Encoding.Json

-- Go compares format strings byte for byte, including invalid UTF-8.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/v2/arshal_time.go#L220-L249
def durationInitFormat (base : UInt64) (format : List UInt8) : Bool × UInt64 :=
  if format == "units".toUTF8.data.toList then (true, 0)
  else if format == "sec".toUTF8.data.toList then (true, 1000000000)
  else if format == "milli".toUTF8.data.toList then (true, 1000000)
  else if format == "micro".toUTF8.data.toList then (true, 1000)
  else if format == "nano".toUTF8.data.toList then (true, 1)
  else if format == "iso8601".toUTF8.data.toList then (true, 8601)
  else (false, base)

theorem durationInitFormat_rejected (base : UInt64) (format : List UInt8) :
    (durationInitFormat base format).1 = false →
    durationInitFormat base format = (false, base) := by
  unfold durationInitFormat
  repeat' split
  all_goals simp_all

end GoLean.Encoding.Json
