import GoLean.Runtime.RangeListStorage
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.AddressRange (Range size)
open GoLean.Runtime.RangeListStorage

private def entries (offset : UInt64) : List Int → List Range
  | a :: b :: tail => ⟨⟨offset + a.toNat.toUInt64⟩, ⟨offset + b.toNat.toUInt64⟩⟩ ::
      entries offset tail
  | _ => []

private def layout (s : Storage) : String :=
  let ranges := String.intercalate "," (s.ranges.map fun r => s!"{r.base.word}:{r.limit.word}")
  s!"{s.capacity}:{s.total}:{ranges}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0] => return layout init
  | offset :: srcCap :: dstCap :: lo :: hi :: raw =>
    let o := offset.toNat.toUInt64
    let rs := entries o raw
    let total := rs.foldl (fun total r => total + size o r) 0
    let s : Storage := ⟨rs, srcCap.toNat, total⟩
    let (c, reuse) := cloneInto s dstCap.toNat
    let r : Range := ⟨⟨o + lo.toNat.toUInt64⟩, ⟨o + hi.toNat.toUInt64⟩⟩
    return s!"{layout c}:{reuse}|{(add o s r).map layout |>.getD "fatal"}"
  | _ => throw (IO.userError "invalid address range storage fixture")
