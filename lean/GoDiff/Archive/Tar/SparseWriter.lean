import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.SparseWriter

open GoLean.Archive.Tar

private def suffix : Nat → List SparseFragment → List SparseFragment
  | _, [] => []
  | pos, f :: tail =>
    if pos ≥ f.length then suffix (pos - f.length) tail
    else {f with length := f.length - pos} :: tail

private def encode (values : List Nat) : String := String.intercalate "." (values.map toString)

def main : IO Unit := runTuple fun row => do
  let [a,b,c,d,start,request,mode,budget,nonzero] := row
    | throw (IO.userError "expected sparse writer fixture")
  let fragments := suffix start.toNat [⟨a.toNat,65⟩,⟨b.toNat,0⟩,⟨c.toNat,66⟩,⟨d.toNat,0⟩]
  let logical := sparseFileWriterLogicalRemaining (a+b+c+d).toNat start.toNat
  let physical := sparseFileWriterPhysicalRemaining
    (fragments.foldl (fun n f => if f.byte == 0 then n else n + f.length) 0)
  let w := sparseFileWriterWrite fragments request.toNat budget.toNat (nonzero == 1)
  let r := sparseFileWriterReadFrom fragments mode.toNat budget.toNat (nonzero == 1)
  return s!"{logical}:{physical} | {w.position}:{w.reply}:{logical-w.position}:{physical-w.bytes.length}:{encode w.bytes} | {r.position}:{r.reply}:{logical-r.position}:{physical-r.bytes.length}:{r.consumed}:{encode r.bytes}[{encode r.seeks}]"
