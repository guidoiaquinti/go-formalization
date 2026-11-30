import GoLean.Time.ZoneLexical
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def octets (raw : List Nat) := String.intercalate "," (raw.map toString)

private def withSuffix : Option (Int × List Nat) → String
  | some (n,s) => s!"{n}:{octets s}"
  | none => "bad"

def main : IO Unit := runTuple fun row => do
  let width :: min :: max :: row := row | throw (IO.userError "expected precision, number bounds and raw input")
  let input := row.map Int.toNat
  let sign := (parseSignedOffset input).map toString |>.getD "panic"
  let gmt := (parseGMT input).map toString |>.getD "panic"
  let zone := (parseTimeZone input).map toString |>.getD "bad"
  let name := match tzsetName input with
    | none => "bad"
    | some (n,s) => s!"{octets n}:{octets s}"
  return s!"{sign}|{gmt}|{zone}|{name}|{withSuffix (tzsetNum width.toNat input min max)}|{withSuffix (tzsetOffset width.toNat input)}"
