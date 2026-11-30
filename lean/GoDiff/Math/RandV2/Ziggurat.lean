import GoLean.Math.RandV2.Ziggurat
import GoDiff.Math.Bits.Tuple

open GoLean.Math.RandV2
open GoLean.Math.RandV2.ZigguratTables

private def describe (x : Sample) : String :=
  s!"{x.bits.map toString |>.getD "source"}:{x.pulls}"

def main : IO Unit := runTuple fun row => do
  let tag :: profile :: tail := row |
    throw (IO.userError "expected operation, profile and input words")
  let word := tail.map Int.toNat
  if tag == 0 then
    return String.intercalate "," (([ke, we, fe, kn, wn, fn].flatMap Array.toList).map toString)
  let arm64 := profile == 2
  let fused := profile == 1
  let samples := [randExpFloat64 arm64 fused word, randNormFloat64 arm64 fused word,
    globalExpFloat64 arm64 fused word, globalNormFloat64 arm64 fused word]
  return String.intercalate "|" (samples.map describe)
