import GoLean.Time.FixedZone
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def bytes (input : List Nat) := String.intercalate "," (input.map toString)

private def wire (w : Nat) (loc : LocationData) : IO String := do
  let [z] := loc.zones | throw (IO.userError "expected a single zone")
  let [tx] := loc.transitions | throw (IO.userError "expected a single transition")
  let some cache := loc.cache | throw (IO.userError "expected a cached zone")
  let zoneWire := fun (z : TZSelection) => s!"{bytes z.name},{z.offset},{z.first},{z.stop},{z.daylight}"
  let queries := [-9223372036854775808,0,9223372036854775807]
  return String.intercalate ":" [
    bytes loc.name,s!"{bytes z.name},{z.offset},{z.daylight}",s!"{tx.whenSec},{tx.index},false,false",
    s!"{cache.first},{cache.stop}",bytes loc.extension,
    String.intercalate ";" (queries.map (fun sec => zoneWire (locationLookup w (some (2,loc)) sec)))]

def main : IO Unit := runTuple fun row => do
  let width :: offset :: raw := row | throw (IO.userError "expected width, offset and zone name")
  let name := raw.map Int.toNat
  let (publicState,shared) := fixedZonePublic name offset
  let publicWire ← wire width.toNat publicState
  let privateZone ← wire width.toNat (fixedZone name offset)
  return s!"{shared}|{publicWire}|{privateZone}"
