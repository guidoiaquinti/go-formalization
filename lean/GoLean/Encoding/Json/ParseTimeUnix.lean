import GoLean.Encoding.Json.TimeLexical
import GoLean.Encoding.Json.Wire.ParseCompare

namespace GoLean.Encoding.Json

open TimeLexical (consumeSign bytesCutByte parseFracBase10 parsePaddedBase10
  negateSecNano mayApplyDurationSign)

/-- Go 1.27.0 arshal_time.go:664–697. Width represents a scale of 10^width,
with 0 ≤ width ≤ 9. The result gives normalized Unix seconds and nanoseconds. -/
def parseTimeUnix (input : List Nat) (width : Nat) : Except String (Int × Int) :=
  let (suffix, negative) := consumeSign input false
  let (wholeBytes, fracBytes) := bytesCutByte suffix 46 true
  let (whole, wholeOK) := Wire.parseUint wholeBytes
  let (fraction, fracOK) := parseFracBase10 (fracBytes.getD []) (9 - width)
  let scale := 10 ^ width
  let nanosPerUnit := 1000000000 / scale
  let saturated := 0xffffffffffffffff
  let (seconds, nanos, parsedWhole, parsedOK) :=
    if width == 0 then (whole, fraction, whole, wholeOK)
    else if wholeOK then
      (whole / scale, (whole % scale) * nanosPerUnit + fraction, whole, true)
    else if whole == saturated then
      let split := wholeBytes.length - width
      let (upper, upperOK) := Wire.parseUint (wholeBytes.take split)
      let (lower, _) := parsePaddedBase10 (wholeBytes.drop split) width
      (upper, lower * nanosPerUnit + fraction, upper, upperOK)
    else (0, 0, whole, false)
  let seconds := mayApplyDurationSign seconds false
  let nanos := Int.ofNat nanos
  let (seconds, nanos) := if negative then negateSecNano seconds nanos else (seconds, nanos)
  if (!parsedOK && parsedWhole != saturated) || !fracOK then .error "syntax"
  else if !parsedOK || negative != decide (seconds < 0) then .error "range"
  else .ok (seconds, nanos)

theorem parseTimeUnix_negativeHalfSecond :
    parseTimeUnix [45, 48, 46, 53] 0 = .ok (-1, 500000000) := rfl

theorem parseTimeUnix_truncatedNegativeNanosecond :
    parseTimeUnix [45, 48, 46, 53] 9 = .error "range" := rfl

end GoLean.Encoding.Json
