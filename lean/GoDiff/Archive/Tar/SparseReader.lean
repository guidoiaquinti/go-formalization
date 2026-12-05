import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.SparseReader

open GoLean.Archive.Tar

private def suffix : Nat → List SparseFragment → List SparseFragment
  | _, [] => []
  | pos, f :: tail =>
    if pos ≥ f.length then suffix (pos - f.length) tail
    else {f with length := f.length - pos} :: tail

private def encode (bytes : List Nat) : String :=
  String.intercalate "." (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let [a,b,c,d,start,request,mode,budget] := row
    | throw (IO.userError "expected sparse reader fixture")
  let fragments := suffix start.toNat [⟨a.toNat,65⟩,⟨b.toNat,0⟩,⟨c.toNat,66⟩,⟨d.toNat,0⟩]
  let logical := sparseFileReaderLogicalRemaining (a+b+c+d).toNat start.toNat
  let physical := sparseFileReaderPhysicalRemaining
    (fragments.foldl (fun n f => if f.byte == 0 then n else n + f.length) 0)
  let read := sparseFileReaderRead fragments request.toNat
  let write := sparseFileReaderWriteTo fragments mode.toNat budget.toNat
  return s!"{logical}:{physical} | {read.bytes.length}:{read.reply}:{read.logical}:{read.physical}:{encode read.bytes} | {write.count}:{write.reply}:{logical-write.position}:{physical-write.used}:{write.cursor}:{encode write.bytes}[{String.intercalate "," write.events}]"
