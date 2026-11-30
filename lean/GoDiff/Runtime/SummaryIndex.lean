import GoLean.Runtime.SummaryIndex
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.SummaryIndex

private def renderPair : Option (UInt64 × UInt64) → String
  | none => "fatal"
  | some (x, y) => s!"{x}:{y}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [offset, level, a, b] =>
    let o := offset.toNat.toUInt64
    let lo := a.toNat.toUInt64
    let hi := b.toNat.toUInt64
    let index := (offAddrToLevelIndex o level lo).map toString |>.getD "fatal"
    let address := (levelIndexToOffAddr o level lo).map toString |>.getD "fatal"
    return s!"{index}|{address}|{renderPair (addrsToSummaryRange o level lo hi)}|{renderPair (blockAlignSummaryRange level lo hi)}|{maxSearchAddr o}"
  | _ => throw (IO.userError "invalid summary index row")
