import GoLean.Encoding.Json.TimeLexical

namespace GoLean.Encoding.Json

private def decimalBytes (n : Nat) : List Nat := (toString n).toList.map Char.toNat

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/v2/arshal_time.go#L462-L486
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/v2/arshal_time.go#L622-L628
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/v2/arshal_time.go#L706-L739
def appendDurationISO8601 (out : List Nat) (duration : Int) : List Nat :=
  if duration == 0 then out ++ [80, 84, 48, 83]
  else
    let (signedOut, magnitude) := TimeLexical.mayAppendDurationSign out duration
    let seconds := magnitude / 1000000000
    let nsec := magnitude % 1000000000
    let minutes := seconds / 60
    let sec := seconds % 60
    let hour := minutes / 60
    let min := minutes % 60
    let out := signedOut ++ [80, 84]
    let out := if hour > 0 then out ++ decimalBytes hour ++ [72] else out
    let out := if min > 0 then out ++ decimalBytes min ++ [77] else out
    if sec > 0 || nsec > 0 then
      TimeLexical.appendFracBase10 (out ++ decimalBytes sec) nsec 9 ++ [83]
    else out

theorem appendDurationISO8601_zero (out : List Nat) :
    appendDurationISO8601 out 0 = out ++ [80, 84, 48, 83] := rfl

theorem appendDurationISO8601_negativeHour :
    appendDurationISO8601 [] (-3600000000000) = [45, 80, 84, 49, 72] := by decide

end GoLean.Encoding.Json
