import GoLean.Runtime.PackedPageSummary
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.PackedPageSummary

def main : IO Unit := runTuple fun row => do
  match row with
  | [a, b, c, raw] =>
    let p := raw.toNat.toUInt64
    let (s, m, e) := unpack p
    return s!"{packPallocSum a.toNat.toUInt64 b.toNat.toUInt64 c.toNat.toUInt64} {start p} {GoLean.Runtime.PackedPageSummary.max p} {finish p} {s} {m} {e}"
  | _ => throw (IO.userError "invalid packed page summary fixture")
