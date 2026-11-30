import GoLean.Time.ZoneSource
import GoDiff.Math.Bits.Tuple

open GoLean.Time

def main : IO Unit := runTuple fun row => do
  let regular :: raw := row | throw (IO.userError "expected native platform and bytes")
  let raw := raw.map Int.toNat
  let path :=
    if regular == 0 then "-" else
      match gorootZoneSource raw with
      | none => "none"
      | some bytes => "some:" ++ String.intercalate "," (bytes.map toString)
  return s!"{containsDotDot raw}|{path}"
