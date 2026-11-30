import GoLean.Runtime.PageCache
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.PageCache

private def result (v : Cache × UInt64 × UInt64) : String :=
  let (c, a, s) := v
  s!"{a}:{s}:{c.base}:{c.free}:{c.scavenged}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [base, free, scav, pages] =>
    let c : Cache := ⟨base.toNat.toUInt64, free.toNat.toUInt64, scav.toNat.toUInt64⟩
    return s!"{empty c}|{result (alloc c pages.toNat.toUInt64)}|{result (allocN c pages.toNat.toUInt64)}"
  | _ => throw (IO.userError "invalid page cache fixture")
