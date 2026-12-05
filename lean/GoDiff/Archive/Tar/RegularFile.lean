import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.RegularFile

open GoLean.Archive.Tar

private def step (r : RegularFileStep) : String :=
  s!"{r.count}:{r.remaining}:{r.reply}:{r.called}"

private def copyRow (r : RegularFileCopy) : String :=
  s!"{r.count}:{r.consumed}:{r.remaining}:{r.reply}:{r.fastCalls}"

def main : IO Unit := runTuple fun row => do
  let [remaining, available, capacity, requested, src, dst, fast, observed] := row
    | throw (IO.userError "expected regular file profile")
  let f : RegularTransfer := ⟨remaining.toNat, available.toNat, capacity.toNat,
    src == 1, dst == 1, fast == 1, false⟩
  let read := regFileReaderRead f.remaining requested.toNat f.available src.toNat
  let write := regFileWriterWrite f.remaining requested.toNat f.capacity f.sinkError
  let r := copyRow (regFileReaderWriteTo f)
  let w := copyRow (regFileWriterReadFrom f)
  return s!"{step read} | {step write} | {r} | {w} | {regFileReaderLogicalRemaining observed}:{regFileReaderPhysicalRemaining observed}:{regFileWriterLogicalRemaining observed}:{regFileWriterPhysicalRemaining observed}"
