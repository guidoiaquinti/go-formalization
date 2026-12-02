import GoLean.Encoding.Json.TimeLexical

namespace GoLean.Encoding.Json

open TimeLexical (negateSecNano appendPaddedBase10 appendFracBase10)

private def decimalBytes (n : Nat) : List Nat := (toString n).toList.map Char.toNat

/-- Go 1.27.0 encoding/json/v2/arshal_time.go:642–659.
The second is signed int64, nanoseconds are normalized, and width
represents a power-of-ten scale at most one billion. -/
def appendTimeUnix (out : List Nat) (sec nsec : Int) (width : Nat) : List Nat :=
  let (out, sec, nsec) :=
    if sec < 0 then (out ++ [45], negateSecNano sec nsec)
    else (out, sec, nsec)
  let seconds := (sec % 2^64).toNat
  let nanos := nsec.toNat
  let scale := 10 ^ width
  if width == 0 then
    appendFracBase10 (out ++ decimalBytes seconds) nanos 9
  else
    let subsecond := nanos / (1000000000 / scale)
    let fraction := (nanos * scale) % 1000000000
    let whole := if seconds < 1000000000 then
      out ++ decimalBytes (seconds * scale + subsecond)
    else appendPaddedBase10 (out ++ decimalBytes seconds) subsecond width
    appendFracBase10 whole fraction 9

theorem appendTimeUnix_negativeNanosecond :
    appendTimeUnix [] (-1) 999999999 9 = [45, 49] := by decide

theorem appendTimeUnix_slowPathPads :
    appendTimeUnix [] 1000000000 1000 3 =
      [49, 48, 48, 48, 48, 48, 48, 48, 48, 48, 48, 48, 48, 46, 48, 48, 49] := by decide

end GoLean.Encoding.Json
