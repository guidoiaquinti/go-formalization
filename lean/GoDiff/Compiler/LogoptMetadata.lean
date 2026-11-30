import GoLean.Compiler.LogoptMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.LogoptMetadata

private def wire (cells : List Nat) : String := String.intercalate "," (cells.map toString)

def main : IO Unit := runTuple fun fields => do
  let format :: a :: al :: ac :: b :: bl :: bc :: size :: i :: j :: raw := fields |
    throw (IO.userError "expected optimizer log metadata")
  let p := normalizedPosition a.toNat al.toNat ac.toNat
  let q := normalizedPosition b.toNat bl.toNat bc.toNat
  let first := newLoggedOpt p q [119] (raw.map Int.toNat) [102] [7]
  let second := newLoggedOpt q p [] [] [] []
  let ids := List.range size.toNat
  let entries := ids.map (fun n => if n % 2 == 0 then first else second)
  let less := if size == 0 then "-" else toString
    (byPosLess (entries[i.toNat]?.getD first).first (entries[j.toNat]?.getD first).first)
  let ((l,c),(lastL,lastC)) := newRange p q
  return String.intercalate "|" [
    (enabled format.toNat).map toString |>.getD "panic", wire first.pass, toString (byPosLen entries),
    less, wire (byPosSwap ids i.toNat j.toNat), s!"{l},{c},{lastL},{lastC}"]
