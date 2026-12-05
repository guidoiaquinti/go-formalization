import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.EncodeCounterParts

open GoLean.Internal.Coverage
open GoLean.Internal.Coverage.EncodeCounter

private def bytes (value : List Nat) : String :=
  ":" ++ String.intercalate "," (value.map toString)

def main : IO Unit := runTuple fun row => do
  let flavor :: segments :: size :: offset :: entries :: strings :: args :: fail ::
      includeFunction :: packageID :: functionID :: data := row
    | throw (IO.userError "expected counter writer profile")
  let hash := (data.take 16).map Int.toNat
  let data := data.drop 16
  let initial := (data.take size.toNat).map Int.toNat
  let values := (data.drop size.toNat).map Int.toNat
  let new := newWriter flavor.toNat
  let state : SliceWriter.WriteSeeker := ⟨initial, BitVec.ofInt 64 offset⟩
  let header := writeHeader new.flavor hash
  let (next, footer) := writeFooter (BitVec.ofInt 32 segments)
  let padded := padToFourByteBoundary state
  let patched := patchSegmentHeader state entries.toNat strings.toNat args.toNat
  let functions := if includeFunction = 0 then [] else [⟨packageID.toNat, functionID.toNat, values⟩]
  let (count, counters, failed) := writeCounters new.flavor (BitVec.ofInt 64 entries) functions (fail != 0)
  return s!"{new.flavor},{new.scratch.length},{new.strings.length},{new.segments.toNat} {bytes header} {next.toNat}{bytes footer} {padded.offset.toNat}{bytes padded.bytes} {patched.offset.toNat}{bytes patched.bytes} {count.toNat},{failed}{bytes counters}"
