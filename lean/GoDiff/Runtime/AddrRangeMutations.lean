import GoLean.Runtime.AddrRangeMutations
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.AddrRangeMutations
open GoLean.Runtime.AddressRange (Range)

private def endpoints (r : Range) : String := s!"{r.base.word}:{r.limit.word}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [op, offset, base, limit, x, y] =>
    let o := offset.toNat.toUInt64
    let a : Range := ⟨⟨o + base.toNat.toUInt64⟩, ⟨o + limit.toNat.toUInt64⟩⟩
    let x := x.toNat.toUInt64
    let y := y.toNat.toUInt64
    match op with
    | 0 =>
      return (subtract o a ⟨⟨o + x⟩, ⟨o + y⟩⟩).map endpoints |>.getD "fatal"
    | 1 | 2 =>
      let (r, addr, ok) := if op == 1 then takeFromFront a x y else takeFromBack a x y
      return s!"{endpoints r}:{addr}:{ok}"
    | 3 => return endpoints (removeGreaterEqual o a ⟨o + x⟩)
    | _ => throw (IO.userError "invalid address range operation")
  | _ => throw (IO.userError "invalid address range mutation fixture")
