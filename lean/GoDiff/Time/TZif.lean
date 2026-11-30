import GoLean.Time.TZif
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def bytes (data : List Nat) : String := String.intercalate "," (data.map toString)
private def bit (value : Bool) : Nat := if value then 1 else 0

def main : IO Unit := runTuple fun row => do
  let now :: length :: raw := row | throw (IO.userError "expected clock, name length and TZif file")
  let input := raw.map Int.toNat
  let name := input.take length.toNat
  let data := (input.drop length.toNat).toArray
  match loadLocationFromTZData name data now with
  | none => return "malformed"
  | some l =>
    let zones := String.intercalate ";" (l.zones.map fun z => s!"{z.offset}:{bit z.dst}:{bytes z.name}")
    let tx := String.intercalate ";" (l.transitions.map fun t =>
      s!"{t.seconds}:{t.zone}:{bit t.standard}:{bit t.utc}")
    let cache := (l.cache.map fun (start, stop, z) =>
      match z with
      | .existing index => s!"{start}:{stop}:{index}"
      | .synthesized zone => s!"{start}:{stop}:new:{zone.offset}:{bit zone.dst}:{bytes zone.name}").getD "nil"
    return s!"{bytes l.name}|{zones}|{tx}|{bytes l.extension}|{cache}"
