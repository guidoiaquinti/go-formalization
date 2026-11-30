import GoLean.Runtime.AddressRangeList
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.AddressRange (Range)
open GoLean.Runtime.AddressRangeList

private def entries (offset : UInt64) : List Int → List Range
  | a :: b :: rest => ⟨⟨offset + a.toNat.toUInt64⟩, ⟨offset + b.toNat.toUInt64⟩⟩ :: entries offset rest
  | _ => []

private def range (r : Range) : String := s!"{r.base.word}:{r.limit.word}"

private def layout (offset : UInt64) (rs : List Range) : String :=
  s!"{totalBytes offset rs}:" ++ String.intercalate "," (rs.map range)

def main : IO Unit := runTuple fun row => do
  match row with
  | offset :: query :: count :: raw =>
    let o := offset.toNat.toUInt64
    let addr := o + query.toNat.toUInt64
    let rs := entries o raw
    let (removed, last) := removeLast o count.toNat.toUInt64 rs
    let greater := (findAddrGreaterEqual o addr rs).map (fun (x, ok) => s!"{x}:{ok}") |>.getD "fatal"
    return s!"{findSucc o addr rs}|{contains o addr rs}|{greater}|{range removed}|{layout o last}|{layout o (removeGreaterEqual o addr rs)}"
  | _ => throw (IO.userError "invalid address range list fixture")
