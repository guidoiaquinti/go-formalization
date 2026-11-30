import GoLean.Encoding.Json.TimeLexical

namespace GoLean.Encoding.Json

open TimeLexical (mayAppendDurationSign appendFracBase10)

-- width is the exponent of the positive power of ten supplied to Go.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/v2/arshal_time.go#L434-L441
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/v2/arshal_time.go#L622-L628
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/v2/arshal_time.go#L706-L739
def appendDurationBase10 (out : List Nat) (duration : Int) (width : Nat) : List Nat :=
  let (signedPrefix, magnitude) := mayAppendDurationSign out duration
  let scale := 10 ^ width
  let whole := (toString (magnitude / scale)).toList.map Char.toNat
  appendFracBase10 (signedPrefix ++ whole) (magnitude % scale) width

theorem appendDurationBase10_integral (out : List Nat) (duration : Int) (width : Nat)
    (h : duration.natAbs % (10 ^ width) = 0) :
    appendDurationBase10 out duration width =
      out ++ (if duration < 0 then [45] else []) ++
        (toString (duration.natAbs / (10 ^ width))).toList.map Char.toNat := by
  by_cases negative : duration < 0 <;>
    simp [appendDurationBase10, mayAppendDurationSign, appendFracBase10, negative, h]

end GoLean.Encoding.Json
