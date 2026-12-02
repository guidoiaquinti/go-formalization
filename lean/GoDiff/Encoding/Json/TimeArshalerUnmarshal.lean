import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.TimeArshalerUnmarshal

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let mode :: index :: raw := row | throw (IO.userError "expected time parse fixture")
  let parsed : Option (Int × Int) := match index with
    | 0 => some (0, 0)
    | 1 => some (3723, 0)
    | 2 => some (0, 125000000)
    | 3 => some (-86400, 0)
    | 4 => some (-3600, 0)
    | _ => none
  let format : TimeUnmarshalFormat :=
    if mode < 2 then .rfc3339 (mode == 1) parsed
    else if mode == 2 then .custom (if index == 0 then some (0, 0) else none)
    else .unix ((mode - 3).toNat * 3)
  let (value, status) := timeArshalerUnmarshal (raw.map Int.toNat) format
  let payload := match value with | none => "zero" | some (s, n) => s!"{s}:{n}"
  return payload ++ "|" ++ status
