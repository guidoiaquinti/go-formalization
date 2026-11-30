import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.WriterCopy

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let [openError, createError, copyError, retained, active] := row |
    throw (IO.userError "expected delegate errors, header retention and raw reader activity")
  let (err, header, read) := writerCopy openError.toNat createError.toNat copyError.toNat (retained != 0) (active != 0)
  return s!"{err}:{header}:{read}"
