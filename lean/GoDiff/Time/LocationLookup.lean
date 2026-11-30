import GoLean.Time.LocationLookup
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def enc (s : List Nat) := String.intercalate "," (s.map toString)
private def name (n : Int) : List Nat :=
  if n == 0 then [65] else if n == 1 then [66] else if n == 2 then [85,84,67] else [255]

def main : IO Unit := runTuple fun row => do
  let [w, mode, count, a, b, c, offsetA, offsetB, offsetC, bits, txCount, first, second, cache, ext, target, sec] := row |
    throw (IO.userError "expected location geometry and selection")
  let mkZone := fun i tag off => LookupZone.mk (name tag) off ((bits.toNat / 2^i) % 2 == 1)
  let zones := [mkZone 0 a offsetA,mkZone 1 b offsetB,mkZone 2 c offsetC].take count.toNat
  let tx := [Transition.mk (-3600) first.toNat,Transition.mk 3600 second.toNat].take txCount.toNat
  let cached := if cache >= 0 then
      zones[cache.toNat]?.map fun z => LookupCache.mk z (-3600) 3600
    else none
  let spec := if ext == 1 then "EST5EDT,M3.2.0,M11.1.0" else if ext == 2 then "UTC0" else if ext == 3 then "bad" else ""
  let actual : LocationData := ⟨[120,255],zones,tx,cached,spec.toUTF8.data.toList.map UInt8.toNat⟩
  let ref := if mode == 0 then none else if mode == 1 then some (1,⟨[85,84,67],[],[],none,[]⟩)
    else some (2,actual)
  let result := locationLookup w.toNat ref sec
  let named := (locationLookupName w.toNat ref (name target) sec).map toString |>.getD "none"
  return s!"{(locationGet ref).1}|{enc (locationString ref)}|{firstZoneUsed actual}|{lookupFirstZone actual}|{enc result.name}:{result.offset},{result.first},{result.stop},{result.daylight}|{named}"
