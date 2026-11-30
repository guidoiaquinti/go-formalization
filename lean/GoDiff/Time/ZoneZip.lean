import GoLean.Time.ZoneZip
import GoDiff.Math.Bits.Tuple

open GoLean.Time

def main : IO Unit := runTuple fun row => do
  let present :: nameLen :: raw := row |
    throw (IO.userError "expected file presence, name length and bytes")
  let bytes := raw.map Int.toNat
  let path := bytes.take nameLen.toNat
  let file := if present == 0 then none else some ((bytes.drop nameLen.toNat).toArray)
  return match loadTzinfoFromZip file path with
  | .missing => "missing"
  | .corrupt => "corrupt"
  | .compressed => "compressed"
  | .data data => "data:" ++ String.intercalate "," (data.map toString)
