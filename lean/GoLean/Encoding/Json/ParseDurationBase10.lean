import GoLean.Encoding.Json.TimeLexical
import GoLean.Encoding.Json.Wire.ParseCompare

namespace GoLean.Encoding.Json

open TimeLexical

/-- Go 1.27.0 encoding/json/v2/arshal_time.go:445–460.
Width is the exponent of the caller's power-of-ten scale. -/
def parseDurationBase10 (input : List Nat) (width : Nat) : Int × String :=
  let (suffix, negative) := consumeSign input false
  let (wholeBytes, fractionBytes) := bytesCutByte suffix 46 true
  let (whole, wholeOK) := Wire.parseUint wholeBytes
  let (frac, fracOK) := parseFracBase10 (fractionBytes.getD []) width
  let product := whole * 10^width
  let sum := product + frac
  let duration := mayApplyDurationSign (sum % 2^64) negative
  if (!wholeOK && whole != 2^64 - 1) || !fracOK then (0, "syntax")
  else if !wholeOK || sum >= 2^64 || negative != (duration < 0) then (0, "range")
  else (duration, "ok")

theorem parseDurationBase10_negativeZero :
    parseDurationBase10 [45, 48] 9 = (0, "range") := by decide

theorem parseDurationBase10_bareDot :
    parseDurationBase10 [49, 46] 9 = (0, "syntax") := by decide

end GoLean.Encoding.Json
