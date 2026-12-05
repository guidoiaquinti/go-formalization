import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.EncodeCounterSegments

open GoLean.Internal.Coverage.EncodeCounter

private def wire (data : List Nat) : String := ":" ++ String.intercalate "," (data.map toString)

def main : IO Unit := runTuple fun row => do
  let flavor :: present :: size :: secondFails :: count :: rest := row
    | throw (IO.userError "expected flavor, arg flag, value length and function count")
  let hash := (rest.take 16).map Int.toNat
  let value := ((rest.drop 16).take size.toNat).map Int.toNat
  let counters := (rest.drop (16+size.toNat)).map Int.toNat
  let args : Args := if present = 0 then [] else [([107], value)]
  let funcs := (List.range count.toNat).map fun i => (⟨1, i, counters⟩ : FunctionCounters)
  let (h, first) := writeSegmentPreamble {} args (buildStringTable args)
  let initial := write flavor.toNat hash args funcs
  let second := appendSegment flavor.toNat initial [] [⟨2, 0, counters⟩] (secondFails != 0)
  return s!"{h.strings},{h.args}{wire first} {initial.header.entries.toNat},{initial.segments.toNat}{wire initial.bytes} {second.header.entries.toNat},{second.segments.toNat},{second.failed}{wire second.bytes}"
