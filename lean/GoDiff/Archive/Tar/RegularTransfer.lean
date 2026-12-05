import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.RegularTransfer

open GoLean.Archive.Tar

private def render (r : TransferResult) : String :=
  s!"{r.count}:{r.consumed}:{r.remaining}:{r.reply}:{r.sticky}:{r.fastCalls}"

def main : IO Unit := runTuple fun row => do
  let [remaining, available, capacity, src, dst, fast, sticky] := row
    | throw (IO.userError "expected regular transfer profile")
  let f : RegularTransfer := ⟨remaining.toNat, available.toNat, capacity.toNat,
    src == 1, dst == 1, fast == 1, sticky == 1⟩
  return s!"{render (readerWriteTo f)} | {render (writerReadFrom f)}"
